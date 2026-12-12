package specialdiagnosis

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/rabbitmq/amqp091-go"
	"sourcebuild.cn/code/microservices/geo/internal/rabbitmq/define"
	"sourcebuild.cn/code/microservices/internal/mq/rabbitmq"
)

func consumeWorkNotifications(ctx context.Context, wake func(uint)) {
	for ctx.Err() == nil {
		err := runWorkNotifications(ctx, wake)
		logWorkError(ctx, err)
		if ctx.Err() != nil {
			return
		}

		timer := time.NewTimer(5 * time.Second)
	reconnecting:
		for {
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-workNotifications.ready:
				if taskID, ok := workNotifications.take(); ok {
					wake(taskID)
				}
			case <-timer.C:
				break reconnecting
			}
		}
	}
}

func runWorkNotifications(ctx context.Context, wake func(uint)) error {
	mq, err := rabbitmq.NewRabbitMQ()
	if err != nil {
		return err
	}
	defer mq.Close()
	ch := mq.Channel()
	exchange := define.BusinessExchange
	queue := define.BusinessQueueSpecialDiagnosisWakeQueue
	routingKey := define.BusinessQueueSpecialDiagnosisWakeRoutingKey

	if err := ch.ExchangeDeclare(exchange, "direct", true, false, false, false, nil); err != nil {
		return fmt.Errorf("声明专项诊断交换机: %w", err)
	}
	if _, err := ch.QueueDeclare(queue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("声明专项诊断唤醒队列: %w", err)
	}
	if err := ch.QueueBind(queue, routingKey, exchange, false, nil); err != nil {
		return fmt.Errorf("绑定专项诊断唤醒队列: %w", err)
	}
	messages, err := ch.ConsumeWithContext(ctx, queue, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("订阅专项诊断唤醒队列: %w", err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-workNotifications.ready:
			taskID, ok := workNotifications.take()
			if !ok {
				continue
			}
			err := ch.PublishWithContext(ctx, exchange, routingKey, false, false, amqp091.Publishing{
				ContentType: "text/plain", DeliveryMode: amqp091.Persistent, Body: []byte(strconv.FormatUint(uint64(taskID), 10)),
			})
			if err != nil {
				wake(taskID)
				return fmt.Errorf("投递专项诊断唤醒消息: %w", err)
			}
		case msg, ok := <-messages:
			if !ok {
				return fmt.Errorf("专项诊断唤醒队列连接已关闭")
			}

			if taskID, err := strconv.ParseUint(string(msg.Body), 10, strconv.IntSize); err == nil || string(msg.Body) == "wake" {
				wake(uint(taskID))
			}
			if err := msg.Ack(false); err != nil {
				return fmt.Errorf("确认专项诊断唤醒消息: %w", err)
			}
		}
	}
}
