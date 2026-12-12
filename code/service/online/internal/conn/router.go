package conn

import (
	"encoding/json"

	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
)

type Router struct {
	handlers map[string]MessageHandler
}

func NewRouter() *Router {
	return &Router{
		handlers: make(map[string]MessageHandler),
	}
}

func (r *Router) Handle(action string, handler MessageHandler) {
	r.handlers[action] = handler
}

func HandleJSON[T any](r *Router, action string, handler func(cn *Connection, data T)) {
	r.Handle(action, func(cn *Connection, raw json.RawMessage) {
		var data T
		if err := json.Unmarshal(raw, &data); err != nil {
			flog.Error("消息反序列化失败", zap.String("action", action), zap.Error(err))
			return
		}
		handler(cn, data)
	})
}

func (r *Router) Dispatch(cn *Connection, msg ClientMessage) {
	if msg.Action == "" {
		return
	}

	handler, ok := r.handlers[msg.Action]
	if !ok {
		flog.Warn("未注册的消息类型", zap.String("action", msg.Action))
		return
	}

	handler(cn, msg.Data)
}
