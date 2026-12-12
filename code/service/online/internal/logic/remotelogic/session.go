package remotelogic

import (
	"context"
	"errors"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/online/internal/remotecontrol"
	"sourcebuild.cn/code/microservices/online/internal/types/remotereq"
)

type SessionLogic struct {
	Ctx      context.Context
	Manager  *remotecontrol.Manager
	Identity remotecontrol.Identity
	Origin   string
}

func responseError(err error) (any, error) {
	var request *remotecontrol.RequestError
	if errors.As(err, &request) {
		return fres.ClientErrResp(fres.StatusClientErr, request.Message)
	}
	return fres.InternalErrResp(fres.StatusInternalErr, "窗口远控服务异常", err)
}

func (l *SessionLogic) Create(request remotereq.CreateSessionRequest) (any, error) {
	session, ticket, err := l.Manager.Create(l.Ctx, l.Identity, request.DeviceID, l.Origin)
	if err != nil {
		return responseError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "远控连接已就绪", Result: fit.H{
		"session_id": session.ID, "ticket": ticket, "ws_path": "/online/common/ws/remote/connect", "expires_at": session.ExpiresAt, "ice_servers": session.ICEServers,
	}}, nil
}

func (l *SessionLogic) Revoke(id string) (any, error) {
	if err := l.Manager.Revoke(l.Ctx, l.Identity, id); err != nil {
		return responseError(err)
	}
	return fres.ResponseOK{Code: fres.StatusOK, Msg: "远控已结束"}, nil
}
