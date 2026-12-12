package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
)

func GetFileListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.GetFileListRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.FileManageLogic{PG: svcCtx.PG.WithContext(c.Request.Context())}).GetFileList(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetDirectoryListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var parentId *uint
		if v := c.Query("parent_id"); v != "" {
			id, err := strconv.ParseUint(v, 10, 0)
			if err != nil {
				fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：parent_id必须为正整数"})
				return
			}
			pid := uint(id)
			parentId = &pid
		}

		resp, err := (&logic.FileManageLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).GetDirectoryList(parentId)
		fres.ResponseOtel(c, resp, err)
	}
}

func UpdateFileManageACLHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.UpdateFileManageACLRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.FileManageLogic{PG: svcCtx.PG.WithContext(c.Request.Context())}).UpdateFileManageACL(c.Param("id"), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetStorageOverviewHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.FileManageLogic{PG: svcCtx.PG.WithContext(c.Request.Context())}).GetStorageOverview()
		fres.ResponseOtel(c, resp, err)
	}
}

func GetDirectoryTreeHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		resp, err := (&logic.FileManageLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).GetDirectoryTree()
		fres.ResponseOtel(c, resp, err)
	}
}

func CreateDirectoryHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.CreateDirectoryRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.FileManageLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CreateDirectory(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteDirectoryHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil || id <= 0 {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：id必须为正整数"})
			return
		}

		resp, err := (&logic.FileManageLogic{DB: svcCtx.DB.WithContext(c.Request.Context()), PG: svcCtx.PG.WithContext(c.Request.Context())}).DeleteDirectory(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func EditDirectoryHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.EditDirectoryRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.FileManageLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).EditDirectory(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetUploadCredentialHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.GetUploadCredentialRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.FileManageLogic{}).GetUploadCredential(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SaveFileManageHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.SaveFileManageRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		userId, err := reqheader.ExtractUserId(c)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&logic.FileManageLogic{PG: svcCtx.PG.WithContext(c.Request.Context())}).SaveFileManage(userId, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteFileManageHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "id不能为空"})
			return
		}

		resp, err := (&logic.FileManageLogic{PG: svcCtx.PG.WithContext(c.Request.Context())}).DeleteFileManage(id)
		fres.ResponseOtel(c, resp, err)
	}
}
