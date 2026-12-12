package seodiagnose

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/rabbitmq/amqp091-go"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
	"time"
)

const QueueName = "geo.seo-diagnose.task"

func declareQueue(m *rabbitmq.Option) error {
	_, err := m.Channel().QueueDeclare(QueueName, true, false, false, false, amqp091.Table{"x-single-active-consumer": true, "x-message-ttl": int32(120000), "x-max-length": int32(200), "x-overflow": "reject-publish"})
	return err
}

func Publish(ctx context.Context, id uint) error {
	m, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return err
	}
	defer m.Close()
	if err = declareQueue(m); err != nil {
		return err
	}
	if err = m.Channel().Confirm(false); err != nil {
		return err
	}
	confirms := m.Channel().NotifyPublish(make(chan amqp091.Confirmation, 1))
	body, err := json.Marshal(struct {
		ID uint `json:"id"`
	}{id})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err = m.Channel().PublishWithContext(ctx, "", QueueName, true, false, amqp091.Publishing{ContentType: "application/json", DeliveryMode: amqp091.Persistent, Body: body}); err != nil {
		return err
	}
	select {
	case confirmation, ok := <-confirms:
		if !ok || !confirmation.Ack {
			return errors.New("SEO任务投递未确认")
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
