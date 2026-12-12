package consumer

import (
	"context"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/geo/internal/rabbitmq/define"
	"sourcebuild.cn/code/microservices/geo/internal/rabbitmq/logic"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
)

type AICreationConsumer struct {
	mq     *rabbitmq.Option
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	sem    chan struct{}
}

func NewAICreationConsumer() (*AICreationConsumer, error) {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return nil, err
	}

	const maxConcurrent = 3
	ctx, cancel := context.WithCancel(context.Background())
	sem := make(chan struct{}, maxConcurrent)
	for i := 0; i < maxConcurrent; i++ {
		sem <- struct{}{}
	}

	return &AICreationConsumer{
		mq:     m,
		ctx:    ctx,
		cancel: cancel,
		sem:    sem,
	}, nil
}

func (a *AICreationConsumer) Run() {
	go a.consume()
}

func (a *AICreationConsumer) Close() {
	a.cancel()
	a.wg.Wait()
	a.mq.Close()
}

func (a *AICreationConsumer) consume() {
	err := a.mq.Channel().ExchangeDeclare(define.BusinessExchange, "direct", true, false, false, false, nil)
	if err != nil {
		flog.Error("[mq] ai creation exchange declare failed", zap.Error(err))
		panic(err)
	}

	queue, err := a.mq.Channel().QueueDeclare(define.BusinessQueueAICreationQueue, true, false, false, false, nil)
	if err != nil {
		flog.Error("[mq] ai creation queue declare failed", zap.Error(err))
		panic(err)
	}

	err = a.mq.Channel().QueueBind(queue.Name, define.BusinessQueueAICreationRoutingKey, define.BusinessExchange, false, nil)
	if err != nil {
		flog.Error("[mq] ai creation queue binding to business exchange failed", zap.Error(err))
		panic(err)
	}

	messages, err := a.mq.Channel().Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		flog.Error("[mq] ai creation queue consume failed", zap.Error(err))
		panic(err)
	}

	for {
		select {
		case <-a.ctx.Done():
			a.wg.Wait()
			return
		case <-a.sem:
		}

		select {
		case <-a.ctx.Done():
			a.sem <- struct{}{}
			a.wg.Wait()
			return
		case msg, ok := <-messages:
			if !ok {
				a.sem <- struct{}{}
				flog.Info("[mq] ai creation channel closed")
				return
			}

			if len(msg.Body) == 0 {
				a.sem <- struct{}{}
				if err = msg.Ack(false); err != nil {
					flog.Error("[mq] ai creation task queue ack failed", zap.Error(err))
				}
				continue
			}

			a.wg.Add(1)
			go func(msg amqp091.Delivery) {
				defer func() {
					a.sem <- struct{}{}
					a.wg.Done()
				}()

				a.handlerMsg(msg)
			}(msg)
		}
	}
}

func (a *AICreationConsumer) handlerMsg(msg amqp091.Delivery) {
	l, err := logic.NewAICreationLogic(msg, msg.Body)
	if err != nil {
		flog.Error("[mq] ai creation logic failed", zap.Error(err))
		if err = msg.Nack(false, true); err != nil {
			flog.Error("mq nack failed", zap.Error(err))
		}
		time.Sleep(time.Second)
		return
	}

	l.Handle()
}
