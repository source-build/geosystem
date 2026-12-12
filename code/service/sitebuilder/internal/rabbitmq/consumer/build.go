package consumer

import (
	"context"
	"runtime/debug"
	"sync"

	"github.com/rabbitmq/amqp091-go"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/define"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/logic"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/types"
)

type SiteBuildConsumer struct {
	mq     *rabbitmq.Option
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	sem    chan struct{}
}

const MaxConcurrentTasks = 2

func newSiteBuildConsumer() (*SiteBuildConsumer, error) {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		flog.Warn("[mq] build queue unavailable, database recovery remains active", zap.Error(err))
		m = nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	sem := make(chan struct{}, MaxConcurrentTasks)
	for i := 0; i < MaxConcurrentTasks; i++ {
		sem <- struct{}{}
	}

	return &SiteBuildConsumer{mq: m, ctx: ctx, cancel: cancel, sem: sem}, nil
}

func (c *SiteBuildConsumer) Run() {
	c.wg.Add(2)
	go func() { defer c.wg.Done(); c.consume() }()
	go func() { defer c.wg.Done(); c.reconcileBuilds() }()
}

func (c *SiteBuildConsumer) Close() {
	c.cancel()
	c.wg.Wait()
	if c.mq != nil {
		c.mq.Close()
	}
}

func (c *SiteBuildConsumer) consume() {
	if c.mq == nil {
		return
	}
	if err := c.mq.Channel().ExchangeDeclare(define.SiteBuilderBusinessExchange, "direct", true, false, false, false, nil); err != nil {
		flog.Error("[mq] site build exchange declare failed", zap.Error(err))
		return
	}

	queue, err := c.mq.Channel().QueueDeclare(define.SiteBuildRequestedQueue, true, false, false, false, nil)
	if err != nil {
		flog.Error("[mq] site build queue declare failed", zap.Error(err))
		return
	}

	if err = c.mq.Channel().QueueBind(queue.Name, define.SiteBuildRequestedRoutingKey, define.SiteBuilderBusinessExchange, false, nil); err != nil {
		flog.Error("[mq] site build queue binding failed", zap.Error(err))
		return
	}

	messages, err := c.mq.Channel().Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		flog.Error("[mq] site build queue consume failed", zap.Error(err))
		return
	}

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-c.sem:
		}

		select {
		case <-c.ctx.Done():
			c.sem <- struct{}{}
			return
		case msg, ok := <-messages:
			if !ok {
				c.sem <- struct{}{}
				flog.Info("[mq] site build channel closed")
				return
			}

			if len(msg.Body) == 0 {
				c.sem <- struct{}{}
				if err = msg.Ack(false); err != nil {
					flog.Error("[mq] site build ack failed", zap.Error(err))
				}
				continue
			}

			c.wg.Add(1)
			go func(msg amqp091.Delivery) {
				defer func() {
					c.sem <- struct{}{}
					c.wg.Done()
				}()
				c.handleMsg(msg)
			}(msg)
		}
	}
}

func (c *SiteBuildConsumer) handleMsg(msg amqp091.Delivery) {
	defer func() {
		if r := recover(); r != nil {
			flog.Error("[mq] site build panic", zap.Any("recover", r), zap.ByteString("stack", debug.Stack()))
			if err := msg.Ack(false); err != nil {
				flog.Error("[mq] site build ack failed", zap.Error(err))
			}
		}
	}()

	var message types.BuildRequestedMessage
	if err := message.Unmarshal(msg.Body); err != nil {
		flog.Error("[mq] site build message unmarshal failed", zap.Error(err))
		if err = msg.Ack(false); err != nil {
			flog.Error("[mq] site build ack failed", zap.Error(err))
		}
		return
	}

	l := &logic.BuildLogic{DB: fit.PG, Msg: message, Ctx: c.ctx}
	l.Handle()

	if err := msg.Ack(false); err != nil {
		flog.Error("[mq] site build ack failed", zap.Uint("buildId", message.BuildID), zap.Error(err))
	}
}
