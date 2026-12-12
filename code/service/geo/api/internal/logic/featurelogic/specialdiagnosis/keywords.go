package specialdiagnosis

import (
	"context"
	"encoding/json"
	"time"

	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/geo/api/internal/access"
	materiallogic "sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/material"
	materialreq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/material"
	requests "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/specialdiagnosis"
	special "sourcebuild.cn/code/microservices/geo/internal/specialdiagnosis"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
)

func (l *Logic) Keywords(input requests.KeywordListRequest) (any, error) {
	db, tenant, user := l.PG, l.TenantID, l.UserID
	owner := user
	tenantScope := false
	if input.Source != "" || (input.OwnerID != 0 && input.OwnerID != user) {
		var err error
		tenantScope, err = access.CanManageTenantForPlatform(l.Ctx, l.PlatformID, l.UserID)
		if err != nil {
			return diagnosticError("读取租户成员权限失败", err)
		}
		if input.OwnerID != 0 && input.OwnerID != user && !tenantScope {
			return diagnosticError("无权使用租户成员的关键词", nil)
		}
		if tenantScope && !input.OwnOnly {
			owner = input.OwnerID
		}
	}
	if input.Source == "topic" {
		rows, total, err := special.ListTopics(db, tenant, owner, input.KeywordID, input.Content, input.Offset(), input.PageSize)
		if err != nil {
			return diagnosticError("查询专项诊断选题失败", err)
		}
		if tenantScope {
			fillTopicOwnerNames(l.Ctx, rows)
		}
		return success(map[string]any{"rows": rows, "total": total, "tenant_scope": tenantScope})
	}
	if input.Source == "keyword" {
		rows, total, err := special.ListMainKeywords(db, tenant, owner, input.MainKeyword, input.Offset(), input.PageSize)
		if err != nil {
			return diagnosticError("查询专项诊断主关键词失败", err)
		}
		return success(map[string]any{"rows": rows, "total": total})
	}
	active := 0
	req := materialreq.QueryKeywordListRequest{
		PageRequest: input.PageRequest, MainKeyword: input.MainKeyword, Status: &active,
	}
	logic := materiallogic.KeywordLogic{PG: db, Svc: l.Svc, Ctx: l.Ctx}
	return logic.KeywordList(tenant, owner, req)
}

func fillTopicOwnerNames(ctx context.Context, rows []special.SelectableTopic) {
	ids := make([]uint, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.OwnerID)
	}
	names := lookupUserNames(ctx, ids)
	for i := range rows {
		rows[i].OwnerName = names[rows[i].OwnerID]
	}
}

func lookupUserNames(ctx context.Context, userIDs []uint) map[uint]string {
	ids := make([]uint64, 0, len(userIDs))
	seen := make(map[uint]bool, len(userIDs))
	for _, id := range userIDs {
		if id != 0 && !seen[id] {
			ids = append(ids, uint64(id))
			seen[id] = true
		}
	}
	if len(ids) == 0 {
		return nil
	}
	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Warn("连接用户服务读取专项诊断用户昵称失败", zap.Error(err))
		return nil
	}
	defer conn.Close()

	rpcCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	result, err := userpb.NewUserInfoClient(conn).BatchGetUserInfo(rpcCtx, &userpb.BatchGetUserInfoRequest{
		Ids: ids, Fields: "id,nick_name",
	})
	if err != nil {
		flog.Warn("读取专项诊断用户昵称失败", zap.Error(err))
		return nil
	}
	var users []struct {
		ID       uint   `json:"id"`
		NickName string `json:"nick_name"`
	}
	if err := json.Unmarshal(result.GetResult(), &users); err != nil {
		flog.Warn("解析专项诊断用户昵称失败", zap.Error(err))
		return nil
	}
	names := make(map[uint]string, len(users))
	for _, user := range users {
		names[user.ID] = user.NickName
	}
	return names
}
