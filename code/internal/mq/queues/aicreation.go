package queues

import (
	"github.com/rabbitmq/amqp091-go"
	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/internal/mq/exchange"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
)

type AiSuiteQueue struct {
	mq *rabbitmq.Option
}

func NewAiSuiteQueue() (*AiSuiteQueue, error) {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return nil, err
	}
	return &AiSuiteQueue{mq: m}, nil
}

func (a *AiSuiteQueue) Close() {
	a.mq.Close()
}

func (a *AiSuiteQueue) Publish(h fit.H) error {
	err := a.mq.Channel().ExchangeDeclare(exchange.AiCreationBusinessExchange, "direct", true, false, false, false, nil)
	if err != nil {
		return err
	}

	err = a.mq.Channel().Publish(exchange.AiCreationBusinessExchange, BusinessQueueAiSuiteRoutingKey, false, false, amqp091.Publishing{
		ContentType: "text/plain",
		Body:        []byte(h.ToString()),
	})
	if err != nil {
		return err
	}

	return nil
}

type AiFashionQueue struct {
	mq *rabbitmq.Option
}

func NewAiFashionQueue() (*AiFashionQueue, error) {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return nil, err
	}
	return &AiFashionQueue{mq: m}, nil
}

func (a *AiFashionQueue) Close() {
	a.mq.Close()
}

func (a *AiFashionQueue) Publish(h fit.H) error {
	err := a.mq.Channel().ExchangeDeclare(exchange.AiCreationBusinessExchange, "direct", true, false, false, false, nil)
	if err != nil {
		return err
	}

	err = a.mq.Channel().Publish(exchange.AiCreationBusinessExchange, BusinessQueueAiFashionRoutingKey, false, false, amqp091.Publishing{
		ContentType: "text/plain",
		Body:        []byte(h.ToString()),
	})
	if err != nil {
		return err
	}

	return nil
}
