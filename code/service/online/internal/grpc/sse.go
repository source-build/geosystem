package grpc

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"sourcebuild.cn/code/microservices/internal/pb/onlinepb"
	"sourcebuild.cn/code/microservices/online/internal/sse"
	"sourcebuild.cn/code/microservices/online/internal/svc"
)

type SseLogic struct {
	onlinepb.UnimplementedSseServer
	svcCtx *svc.ServiceContext
}

func (s SseLogic) GetUserOnlineInfo(ctx context.Context, request *onlinepb.GetUserOnlineInfoRequest) (*onlinepb.GetUserOnlineInfoResponse, error) {
	uids := request.Uids
	if len(uids) == 0 {
		return nil, status.Error(codes.InvalidArgument, "用户ID列表不能为空")
	}

	redisKey := sse.OnlineUserListKey()

	pipe := s.svcCtx.Redis.Pipeline()
	cmds := make([]*redis.FloatCmd, len(uids))

	for i, uid := range uids {

		cmds[i] = pipe.ZScore(ctx, redisKey, uid)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		flog.Error("批量查询用户上线时间失败", zap.Error(err))
		return nil, err
	}

	result := make(map[string]int64)

	var score float64
	for i, cmd := range cmds {
		score, err = cmd.Result()
		if err != nil && !errors.Is(err, redis.Nil) {
			flog.Error("查询用户上线时间失败", zap.Error(err))
			continue
		}

		if score > 0 {
			result[uids[i]] = int64(score)
		}

	}

	return &onlinepb.GetUserOnlineInfoResponse{
		UserOnlineInfos: result,
	}, nil
}
