package producer

import (
	"github.com/rabbitmq/amqp091-go"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/define"
	"sourcebuild.cn/code/microservices/sitebuilder/internal/rabbitmq/types"
)

type SiteBuildQueue struct {
	mq *rabbitmq.Option
}

func NewSiteBuildQueue() (*SiteBuildQueue, error) {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return nil, err
	}
	return &SiteBuildQueue{mq: m}, nil
}

func (q *SiteBuildQueue) Close() {
	q.mq.Close()
}

func (q *SiteBuildQueue) Publish(msg types.BuildRequestedMessage) error {
	if err := q.mq.Channel().ExchangeDeclare(define.SiteBuilderBusinessExchange, "direct", true, false, false, false, nil); err != nil {
		return err
	}

	body, err := msg.Marshal()
	if err != nil {
		return err
	}

	return q.mq.Channel().Publish(define.SiteBuilderBusinessExchange, define.SiteBuildRequestedRoutingKey, false, false, amqp091.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}
