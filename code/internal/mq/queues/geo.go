package queues

import (
	"github.com/rabbitmq/amqp091-go"
	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/internal/mq/exchange"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
)

type AIDiagnosisQueue struct {
	mq *rabbitmq.Option
}

func NewAIDiagnosisQueue() (*AIDiagnosisQueue, error) {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return nil, err
	}

	return &AIDiagnosisQueue{mq: m}, nil
}

func (a *AIDiagnosisQueue) Close() {
	a.mq.Close()
}

func (a *AIDiagnosisQueue) Publish(h fit.H) error {
	err := a.mq.Channel().ExchangeDeclare(exchange.GeoBusinessExchange, "direct", true, false, false, false, nil)
	if err != nil {
		return err
	}

	err = a.mq.Channel().Publish(exchange.GeoBusinessExchange, BusinessQueueAIDiagnosisRoutingKey, false, false, amqp091.Publishing{
		ContentType: "text/plain",
		Body:        []byte(h.ToString()),
	})
	if err != nil {
		return err
	}

	return nil
}

func (a *AIDiagnosisQueue) PublishCallback(h fit.H) error {
	err := a.mq.Channel().ExchangeDeclare(exchange.AIDiagnosisCallbackExchange, "fanout", true, false, false, false, nil)
	if err != nil {
		return err
	}

	err = a.mq.Channel().Publish(exchange.AIDiagnosisCallbackExchange, "", false, false, amqp091.Publishing{
		ContentType: "text/plain",
		Body:        []byte(h.ToString()),
	})
	if err != nil {
		return err
	}

	return nil
}

type AICreationQueue struct {
	mq *rabbitmq.Option
}

func NewAICreationQueue() (*AICreationQueue, error) {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return nil, err
	}

	return &AICreationQueue{mq: m}, nil
}

func (a *AICreationQueue) Close() {
	a.mq.Close()
}

func (a *AICreationQueue) Publish(h fit.H) error {
	err := a.mq.Channel().ExchangeDeclare(exchange.GeoBusinessExchange, "direct", true, false, false, false, nil)
	if err != nil {
		return err
	}

	err = a.mq.Channel().Publish(exchange.GeoBusinessExchange, BusinessQueueAICreationRoutingKey, false, false, amqp091.Publishing{
		ContentType: "text/plain",
		Body:        []byte(h.ToString()),
	})
	if err != nil {
		return err
	}

	return nil
}

type AIDiagnoseOptimizeReportQueue struct {
	mq *rabbitmq.Option
}

func NewAIDiagnoseOptimizeReportQueue() (*AIDiagnoseOptimizeReportQueue, error) {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return nil, err
	}

	return &AIDiagnoseOptimizeReportQueue{mq: m}, nil
}

func (a *AIDiagnoseOptimizeReportQueue) Close() {
	a.mq.Close()
}

func (a *AIDiagnoseOptimizeReportQueue) Publish(h fit.H) error {
	err := a.mq.Channel().ExchangeDeclare(exchange.GeoBusinessExchange, "direct", true, false, false, false, nil)
	if err != nil {
		return err
	}

	err = a.mq.Channel().Publish(exchange.GeoBusinessExchange, BusinessQueueAIDiagnoseOptimizeReportRoutingKey, false, false, amqp091.Publishing{
		ContentType: "text/plain",
		Body:        []byte(h.ToString()),
	})
	if err != nil {
		return err
	}

	return nil
}
