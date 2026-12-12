package taskqueue

import (
	"log"
	"time"

	"github.com/go-jose/go-jose/v4/json"
	"github.com/rabbitmq/amqp091-go"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
	"sourcebuild.cn/code/microservices/online/internal/rabbitmq/define"
	"sourcebuild.cn/code/microservices/online/internal/sse"
)

type SSEMsgContent struct {
	U string `json:"u,omitempty"`
	D any    `json:"d"`
	I string `json:"i"`
	C string `json:"c,omitempty"`
}

type SSEQueue struct {
	instanceId string

	mq *rabbitmq.Option
}

func NewSSEQueue() (*SSEQueue, error) {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return nil, err
	}

	return &SSEQueue{instanceId: viper.GetString("service.port"), mq: m}, nil
}

func (m *SSEQueue) Run() {
	go m.consume()
}

func (m *SSEQueue) Close() {
	m.mq.Close()
}

func (m *SSEQueue) consume() {
	err := m.mq.Channel().ExchangeDeclare(define.OnlineBusinessExchange, "fanout", true, false, false, false, nil)
	if err != nil {
		flog.Error("exchange an error occurred", zap.Error(err))
		panic(err)
	}

	queue, err := m.mq.Channel().QueueDeclare("", false, false, true, false, nil)
	if err != nil {
		flog.Error("wechat mp push queue an error occurred", zap.Error(err))
		panic(err)
	}

	err = m.mq.Channel().QueueBind(queue.Name, "", define.OnlineBusinessExchange, false, nil)
	if err != nil {
		flog.Error("wechat mp push queue binding to business exchange failed", zap.Error(err))
		panic(err)
	}

	messages, err := m.mq.Channel().Consume(queue.Name, "", false, false, false, false, nil)
	if err != nil {
		flog.Error("wechat mp push queue consume failed", zap.Error(err))
		panic(err)
	}

	for msg := range messages {
		if len(msg.Body) == 0 {
			if err = msg.Ack(false); err != nil {
				log.Println("[mq] wechat mp push queue ack failed", err.Error())
			}
			continue
		}

		go m.handlerMsg(msg)

		time.Sleep(time.Millisecond * 100)
	}
}

func (m *SSEQueue) handlerMsg(msg amqp091.Delivery) {
	defer func() {
		if err := msg.Ack(false); err != nil {
			flog.Error("mq ack failed", zap.Error(err))
		}
	}()

	var msgContent SSEMsgContent
	err := json.Unmarshal(msg.Body, &msgContent)
	if err != nil {
		flog.Error("[SSE MQ]:消息解析失败", zap.Error(err))
		return
	}

	if msgContent.I != m.instanceId {
		return
	}

	if msgContent.U == "" && msgContent.C == "" {
		return
	}

	if msgContent.C != "" {
		_ = sse.GetServer().BroadcastToConnection(msgContent.C, msgContent.D)
		return
	}

	if msgContent.U != "" {
		_ = sse.GetServer().BroadcastToUser(msgContent.U, msgContent.D)
	}
}
