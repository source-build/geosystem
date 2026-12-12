package remotecontrol

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/source-build/go-fit/frpc"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
)

func enforceRemote(ctx context.Context, identity Identity) error {
	client, err := frpc.NewClient("authentication")
	if err != nil {
		return err
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	subject := strconv.FormatUint(uint64(identity.UserID), 10)
	if strings.HasPrefix(identity.PlatformID, "2") {
		subject = ""
	}
	if strings.HasPrefix(identity.PlatformID, "3") {
		subject = "tu"
	}
	response, err := authenticationpb.NewRoutePermissionClient(client).Enforce(ctx, &authenticationpb.EnforceRequest{Sub: subject, Obj: "/online/remote/session", Act: "POST"})
	if err != nil {
		return err
	}
	if response.GetCode() != 0 {
		return denied("没有窗口远控权限或权限已撤销")
	}
	return nil
}
