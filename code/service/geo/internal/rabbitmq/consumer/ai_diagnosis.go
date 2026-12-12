package consumer

import (
	"context"
	"sync"

	"github.com/rabbitmq/amqp091-go"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/geo/internal/rabbitmq/define"
	"sourcebuild.cn/code/microservices/geo/internal/rabbitmq/logic"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
)

type AIDiagnosisConsumer struct {
	mq     *rabbitmq.Option
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	sem    chan struct{}
}

func NewAIDiagnosisConsumer() (*AIDiagnosisConsumer, error) {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return nil, err
	}

	const maxConcurrent = 10
	ctx, cancel := context.WithCancel(context.Background())
	sem := make(chan struct{}, maxConcurrent)
	for i := 0; i < maxConcurrent; i++ {
		sem <- struct{}{}
	}

	return &AIDiagnosisConsumer{
		mq:     m,
		ctx:    ctx,
		cancel: cancel,
		sem:    sem,
	}, nil
}

func (a *AIDiagnosisConsumer) Run() {
	go a.consume()
}

func (a *AIDiagnosisConsumer) Close() {
	a.cancel()
	a.wg.Wait()
	a.mq.Close()
}

func (a *AIDiagnosisConsumer) consume() {
	err := a.mq.Channel().ExchangeDeclare(define.BusinessExchange, "direct", true, false, false, false, nil)
	if err != nil {
		flog.Error("wechat official push queue exchange an error occurred", zap.Error(err))
		panic(err)
	}

	queue, err := a.mq.Channel().QueueDeclare(define.BusinessQueueAIDiagnosisQueue, true, false, false, false, nil)
	if err != nil {
		flog.Error("wechat official push queue an error occurred", zap.Error(err))
		panic(err)
	}

	err = a.mq.Channel().QueueBind(queue.Name, define.BusinessQueueAIDiagnosisRoutingKey, define.BusinessExchange, false, nil)
	if err != nil {
		flog.Error("wechat official push queue binding to business exchange failed", zap.Error(err))
		panic(err)
	}

	messages, err := a.mq.Channel().Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		flog.Error("wechat official push queue consume failed", zap.Error(err))
		panic(err)
	}

	for {
		select {
		case <-a.ctx.Done():
			a.wg.Wait()
			return
		case msg, ok := <-messages:
			if !ok {
				flog.Info("[mq] ai diagnosis channel closed")
				return
			}

			if len(msg.Body) == 0 {
				if err = msg.Ack(false); err != nil {
					flog.Error("[mq] ai diagnosis task queue ack failed", zap.Error(err))
				}
				continue
			}

			<-a.sem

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

func (a *AIDiagnosisConsumer) handlerMsg(msg amqp091.Delivery) {
	l, err := logic.NewAIDiagnosisLogic(msg, msg.Body)
	if err != nil {
		flog.Error("[mq] ai diagnosis logic failed", zap.Error(err))
		if err = msg.Ack(false); err != nil {
			flog.Error("mq ack failed", zap.Error(err))
		}
		return
	}

	l.Handle()
}
