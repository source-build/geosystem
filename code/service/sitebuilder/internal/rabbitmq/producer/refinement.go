package producer

import (
	"github.com/rabbitmq/amqp091-go"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/define"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/types"
)

type RefinementTurnQueue struct{ mq *rabbitmq.Option }

func NewRefinementTurnQueue() (*RefinementTurnQueue, error) {
	mq, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return nil, err
	}
	return &RefinementTurnQueue{mq: mq}, nil
}

func (q *RefinementTurnQueue) Close() { q.mq.Close() }

func (q *RefinementTurnQueue) Publish(msg types.RefinementTurnMessage) error {
	ch := q.mq.Channel()
	if err := ch.ExchangeDeclare(define.SiteBuilderBusinessExchange, "direct", true, false, false, false, nil); err != nil {
		return err
	}
	queue, err := ch.QueueDeclare(define.RefinementTurnQueue, true, false, false, false, nil)
	if err != nil {
		return err
	}
	if err := ch.QueueBind(queue.Name, define.RefinementTurnRoutingKey, define.SiteBuilderBusinessExchange, false, nil); err != nil {
		return err
	}
	body, err := msg.Marshal()
	if err != nil {
		return err
	}
	return ch.Publish(define.SiteBuilderBusinessExchange, define.RefinementTurnRoutingKey, true, false, amqp091.Publishing{
		ContentType: "application/json", DeliveryMode: amqp091.Persistent, Body: body,
	})
}
