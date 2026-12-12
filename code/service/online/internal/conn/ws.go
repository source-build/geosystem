package conn

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
)

type WSSender struct {
	conn *websocket.Conn
}

func NewWSSender(conn *websocket.Conn) *WSSender {
	return &WSSender{conn: conn}
}

func (s *WSSender) Send(data []byte) error {
	return s.conn.WriteMessage(websocket.TextMessage, data)
}

func (s *WSSender) Close() error {
	return s.conn.Close()
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func WSUpgrade(c *gin.Context) (*websocket.Conn, error) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		flog.Error("WebSocket升级失败", zap.Error(err))
		return nil, err
	}
	return conn, nil
}
