package rabbitmq

import (
	"github.com/rabbitmq/amqp091-go"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

var defRabbitMqUrl = ""

func Init() {
	defRabbitMqUrl = viper.GetString("mq.rabbitmq")
}

type Option struct {
	conn    *amqp091.Connection
	channel *amqp091.Channel
}

func NewRabbitMQ(url ...string) (*Option, error) {
	u := defRabbitMqUrl
	if len(url) > 0 && url[0] != "" {
		u = url[0]
	}

	if u == "" {
		panic("rabbitMQ url empty")
	}

	conn, err := amqp091.Dial(u)
	if err != nil {
		flog.Error("rabbitMQ Dial Error", zap.Error(err))
		return nil, err
	}

	channel, err := conn.Channel()
	if err != nil {
		flog.Error("rabbitMQ Channel Error", zap.Error(err))
		_ = conn.Close()
		return nil, err
	}

	return &Option{conn: conn, channel: channel}, nil
}

func (r *Option) Channel() *amqp091.Channel {
	return r.channel
}

func (r *Option) Conn() *amqp091.Connection {
	return r.conn
}

func (r *Option) Close() {
	if err := r.channel.Close(); err != nil {
		flog.Error("mq channel close failed err", zap.Error(err))
	}

	if err := r.conn.Close(); err != nil {
		flog.Error("mq conn close failed err", zap.Error(err))
	}
}
