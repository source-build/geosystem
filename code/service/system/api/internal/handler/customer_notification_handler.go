package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func customerNotificationLogic(c *gin.Context, svcCtx *svc.ServiceContext) *logic.CustomerNotificationLogic {
	return &logic.CustomerNotificationLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Ctx: c.Request.Context()}
}

func bindCustomerRequest[T any](c *gin.Context) (T, bool) {
	var req T
	if err := c.ShouldBind(&req); err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误：" + err.Error()})
		return req, false
	}
	if err := fit.Validate(req); err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
		return req, false
	}
	return req, true
}

func updateID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id必须为正整数"})
		return 0, false
	}
	return uint(id), true
}

func CreateCustomerNotificationHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindCustomerRequest[types.CreateCustomerNotificationRequest](c)
		if !ok {
			return
		}
		operatorID, ok := extractOperatorID(c)
		if !ok {
			return
		}
		resp, err := customerNotificationLogic(c, svcCtx).CreateCustomerNotification(req, operatorID)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditCustomerNotificationHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := updateID(c)
		if !ok {
			return
		}
		req, ok := bindCustomerRequest[types.EditCustomerNotificationRequest](c)
		if !ok {
			return
		}
		resp, err := customerNotificationLogic(c, svcCtx).EditCustomerNotification(id, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CustomerNotificationListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindCustomerRequest[types.CustomerNotificationListRequest](c)
		if !ok {
			return
		}
		resp, err := customerNotificationLogic(c, svcCtx).CustomerNotificationList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetCustomerNotificationHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := updateID(c)
		if !ok {
			return
		}
		resp, err := customerNotificationLogic(c, svcCtx).GetCustomerNotification(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func PublishCustomerNotificationHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := updateID(c)
		if !ok {
			return
		}
		req, ok := bindCustomerRequest[types.PublishCustomerNotificationRequest](c)
		if !ok {
			return
		}
		resp, err := customerNotificationLogic(c, svcCtx).PublishCustomerNotification(id, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CustomerNotificationDeliveryListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := updateID(c)
		if !ok {
			return
		}
		req, ok := bindCustomerRequest[types.CustomerNotificationDeliveryListRequest](c)
		if !ok {
			return
		}
		resp, err := customerNotificationLogic(c, svcCtx).CustomerNotificationDeliveryList(id, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func RetryCustomerNotificationDeliveryHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := updateID(c)
		if !ok {
			return
		}
		resp, err := customerNotificationLogic(c, svcCtx).RetryCustomerNotificationDelivery(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func AssistCustomerNotificationWritingHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindCustomerRequest[types.AssistCustomerNotificationWritingRequest](c)
		if !ok {
			return
		}
		resp, err := customerNotificationLogic(c, svcCtx).AssistCustomerNotificationWriting(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func AssistCustomerNotificationTaskHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := customerNotificationLogic(c, svcCtx).AssistCustomerNotificationTask(c.Param("task_id"))
		fres.ResponseOtel(c, resp, err)
	}
}
