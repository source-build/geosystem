package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func customerLogic(c *gin.Context, svcCtx *svc.ServiceContext) *logic.CustomerLogic {
	return &logic.CustomerLogic{PG: svcCtx.PG.WithContext(c.Request.Context()), Ctx: c.Request.Context()}
}

func CreateCustomerHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindCustomerRequest[types.CreateCustomerRequest](c)
		if !ok {
			return
		}
		resp, err := customerLogic(c, svcCtx).CreateCustomer(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func CustomerListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindCustomerRequest[types.CustomerListRequest](c)
		if !ok {
			return
		}
		resp, err := customerLogic(c, svcCtx).CustomerList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetCustomerHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("customer_id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "客户编号不能为空"})
			return
		}
		resp, err := customerLogic(c, svcCtx).GetCustomer(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func EditCustomerHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		req, ok := bindCustomerRequest[types.EditCustomerRequest](c)
		if !ok {
			return
		}
		resp, err := customerLogic(c, svcCtx).EditCustomer(c.Param("customer_id"), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func RotateCustomerKeyHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := customerLogic(c, svcCtx).RotateCustomerKey(c.Param("customer_id"))
		fres.ResponseOtel(c, resp, err)
	}
}
