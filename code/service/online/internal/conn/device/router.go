package device

import (
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/mq/queues"
	"sourcebuild.cn/code/microservices/online/internal/conn"
	"sourcebuild.cn/code/microservices/online/internal/remotecontrol"
)

var router = conn.NewRouter()

type AIDiagnosisAcceptData struct {
	TaskID uint   `json:"task_id"`
	Type   string `json:"type"`
	Name   string `json:"name"`
	Finish bool   `json:"finish"`
	Data   string `json:"data"`
}

func init() {
	conn.HandleJSON(router, "remote_signal", func(cn *conn.Connection, data remotecontrol.Signal) {
		if manager := remotecontrol.Current(); manager != nil {
			manager.DeviceSignal(cn, data)
		}
	})
	conn.HandleJSON(router, "ai_diagnosis_accept", func(cn *conn.Connection, data AIDiagnosisAcceptData) {
		mq, err := queues.NewAIDiagnosisQueue()
		if err != nil {
			flog.Error("create ai diagnosis task queue failed", zap.Error(err))
			return
		}
		defer mq.Close()

		if err = mq.PublishCallback(fit.H{"task_id": data.TaskID, "data": data}); err != nil {
			flog.Error("publish ai diagnosis task failed", zap.Error(err))
			return
		}
	})
}
