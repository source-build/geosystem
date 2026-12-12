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

type AIDiagnoseOptimizeReportConsumer struct {
	mq     *rabbitmq.Option
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	sem    chan struct{}
}

func NewAIDiagnoseOptimizeReportConsumer() (*AIDiagnoseOptimizeReportConsumer, error) {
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

	return &AIDiagnoseOptimizeReportConsumer{
		mq:     m,
		ctx:    ctx,
		cancel: cancel,
		sem:    sem,
	}, nil
}

func (a *AIDiagnoseOptimizeReportConsumer) Run() {
	go a.consume()
}

func (a *AIDiagnoseOptimizeReportConsumer) Close() {
	a.cancel()
	a.wg.Wait()
	a.mq.Close()
}

func (a *AIDiagnoseOptimizeReportConsumer) consume() {
	if err := a.mq.Channel().ExchangeDeclare(define.BusinessExchange, "direct", true, false, false, false, nil); err != nil {
		flog.Error("[mq] ai diagnose optimize report exchange declare failed", zap.Error(err))
		panic(err)
	}

	queue, err := a.mq.Channel().QueueDeclare(define.BusinessQueueAIDiagnoseOptimizeReportQueue, true, false, false, false, nil)
	if err != nil {
		flog.Error("[mq] ai diagnose optimize report queue declare failed", zap.Error(err))
		panic(err)
	}

	if err = a.mq.Channel().QueueBind(queue.Name, define.BusinessQueueAIDiagnoseOptimizeReportRoutingKey, define.BusinessExchange, false, nil); err != nil {
		flog.Error("[mq] ai diagnose optimize report queue bind failed", zap.Error(err))
		panic(err)
	}

	messages, err := a.mq.Channel().Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		flog.Error("[mq] ai diagnose optimize report queue consume failed", zap.Error(err))
		panic(err)
	}

	for {
		select {
		case <-a.ctx.Done():
			a.wg.Wait()
			return
		case msg, ok := <-messages:
			if !ok {
				flog.Info("[mq] ai diagnose optimize report channel closed")
				return
			}
			if len(msg.Body) == 0 {
				if err = msg.Ack(false); err != nil {
					flog.Error("[mq] ai diagnose optimize report queue ack failed", zap.Error(err))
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
				a.handleMessage(msg)
			}(msg)
		}
	}
}

func (a *AIDiagnoseOptimizeReportConsumer) handleMessage(msg amqp091.Delivery) {
	l, err := logic.NewAIDiagnoseOptimizeReportLogic(msg, msg.Body)
	if err != nil {
		flog.Error("[mq] new ai diagnose optimize report logic failed", zap.Error(err))
		if ackErr := msg.Ack(false); ackErr != nil {
			flog.Error("[mq] ai diagnose optimize report queue ack failed", zap.Error(ackErr))
		}
		return
	}
	l.Handle()
}
