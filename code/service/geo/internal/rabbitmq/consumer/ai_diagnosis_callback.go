package consumer

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/rabbitmq/amqp091-go"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/geo/internal/rabbitmq/logic"
	"sourcebuild.cn/code/microservices/internal/mq/exchange"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
)

type AIDiagnosisCallbackConsumer struct {
	mq     *rabbitmq.Option
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func NewAIDiagnosisCallbackConsumer() (*AIDiagnosisCallbackConsumer, error) {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &AIDiagnosisCallbackConsumer{
		mq:     m,
		ctx:    ctx,
		cancel: cancel,
	}, nil
}

func (c *AIDiagnosisCallbackConsumer) Run() {
	go c.consume()
}

func (c *AIDiagnosisCallbackConsumer) Close() {
	c.cancel()
	c.wg.Wait()
	c.mq.Close()
}

func (c *AIDiagnosisCallbackConsumer) consume() {
	err := c.mq.Channel().ExchangeDeclare(exchange.AIDiagnosisCallbackExchange, "fanout", true, false, false, false, nil)
	if err != nil {
		flog.Error("[mq] ai diagnosis callback exchange declare failed", zap.Error(err))
		panic(err)
	}

	queue, err := c.mq.Channel().QueueDeclare("", false, false, true, false, nil)
	if err != nil {
		flog.Error("[mq] ai diagnosis callback queue declare failed", zap.Error(err))
		panic(err)
	}

	err = c.mq.Channel().QueueBind(queue.Name, "", exchange.AIDiagnosisCallbackExchange, false, nil)
	if err != nil {
		flog.Error("[mq] ai diagnosis callback queue bind failed", zap.Error(err))
		panic(err)
	}

	messages, err := c.mq.Channel().Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		flog.Error("[mq] ai diagnosis callback consume failed", zap.Error(err))
		panic(err)
	}

	for {
		select {
		case <-c.ctx.Done():
			c.wg.Wait()
			return
		case msg, ok := <-messages:
			if !ok {
				flog.Info("[mq] ai diagnosis callback channel closed")
				return
			}

			if len(msg.Body) == 0 {
				_ = msg.Ack(false)
				continue
			}

			c.wg.Add(1)
			go func(msg amqp091.Delivery) {
				defer c.wg.Done()
				c.handleMsg(msg)
			}(msg)
		}
	}
}

func (c *AIDiagnosisCallbackConsumer) handleMsg(msg amqp091.Delivery) {
	var payload struct {
		TaskID uint            `json:"task_id"`
		Data   json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(msg.Body, &payload); err != nil {
		flog.Error("[mq] ai diagnosis callback unmarshal failed", zap.Error(err))
		_ = msg.Ack(false)
		return
	}

	if payload.TaskID == 0 {
		_ = msg.Ack(false)
		return
	}

	resolved := logic.ResolvePendingTask(payload.TaskID, payload.Data)
	if resolved {
	} else {
	}

	_ = msg.Ack(false)
}
