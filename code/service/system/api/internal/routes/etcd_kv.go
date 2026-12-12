package routes

import (
	"github.com/gin-gonic/gin"
	"sourcebuild.cn/code/microservices/system/api/internal/handler"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
)

// EtcdKVGroup 管理etcd键值
func EtcdKVGroup(g *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	r := g.Group("etcd")

	r.POST("list", handler.QueryEtcdKVListHandler(svcCtx))
	r.POST("detail", handler.GetEtcdKVHandler(svcCtx))
	r.POST("status", handler.GetEtcdStatusHandler(svcCtx))
	r.POST("create", handler.CreateEtcdKVHandler(svcCtx))
	r.POST("update", handler.UpdateEtcdKVHandler(svcCtx))
	r.POST("delete", handler.DeleteEtcdKVHandler(svcCtx))
}
