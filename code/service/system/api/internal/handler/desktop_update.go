package handler

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/smithy-go"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/system/api/internal/logic"
	"sourcebuild.cn/code/microservices/system/api/internal/svc"
	"sourcebuild.cn/code/microservices/system/api/internal/types"
	"sourcebuild.cn/code/microservices/system/models"
)

func desktopLogic(c *gin.Context, ctx *svc.ServiceContext) logic.DesktopUpdateLogic {
	return logic.DesktopUpdateLogic{PG: ctx.PG.WithContext(c.Request.Context())}
}

func desktopResponse(c *gin.Context, result any, err error) {
	var response any
	switch {
	case err == nil:
		response, err = fres.OkResp(fres.StatusOK, "成功", result)
	case errors.Is(err, logic.ErrDesktopRequest), errors.Is(err, logic.ErrDesktopTarget):
		response, err = fres.ClientErrResp(fres.StatusClientErr, err.Error())
	default:
		response, err = fres.InternalErrResp(fres.StatusInternalErr, "桌面端更新操作失败", err)
	}
	fres.ResponseOtel(c, response, err)
}

func bindDesktopRequest(c *gin.Context, req any) bool {
	if err := c.ShouldBind(req); err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "请检查桌面端更新参数"})
		return false
	}
	return true
}

func desktopID(c *gin.Context) (string, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "编号无效"})
		return "", false
	}
	return id.String(), true
}

func DesktopReleaseListHandler(ctx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.DesktopPageRequest
		if !bindDesktopRequest(c, &req) {
			return
		}
		rows, total, err := desktopLogic(c, ctx).Releases(req)
		desktopResponse(c, gin.H{"rows": rows, "total": total}, err)
	}
}

func DesktopUploadHandler(ctx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.DesktopUploadRequest
		if !bindDesktopRequest(c, &req) {
			return
		}
		c.Header("Cache-Control", "no-store")
		result, err := desktopLogic(c, ctx).PrepareUpload(c.Request.Context(), req)
		desktopResponse(c, result, err)
	}
}

func DesktopReleasePublishHandler(ctx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.DesktopReleaseRequest
		if !bindDesktopRequest(c, &req) {
			return
		}
		userID, err := reqheader.ExtractUserId(c)
		if err != nil {
			desktopResponse(c, nil, logic.ErrDesktopRequest)
			return
		}
		files := logic.FileManageLogic{DB: ctx.DB.WithContext(c.Request.Context()), PG: ctx.PG.WithContext(c.Request.Context())}
		result, err := desktopLogic(c, ctx).Publish(c.Request.Context(), req, &files, userID)
		desktopResponse(c, result, err)
	}
}

func DesktopDeviceListHandler(ctx *svc.ServiceContext, forRelease bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.DesktopPageRequest
		if !bindDesktopRequest(c, &req) {
			return
		}
		var releaseID string
		if forRelease {
			id, ok := desktopID(c)
			if !ok {
				return
			}
			releaseID = id
		}
		rows, total, err := desktopLogic(c, ctx).Devices(req, releaseID)
		desktopResponse(c, gin.H{"rows": rows, "total": total}, err)
	}
}

func DesktopDeviceRegisterHandler(ctx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.DesktopDeviceRequest
		if !bindDesktopRequest(c, &req) {
			return
		}
		c.Header("Cache-Control", "no-store")
		device, token, err := desktopLogic(c, ctx).RegisterDevice(req)
		desktopResponse(c, gin.H{"device": device, "token": token}, err)
	}
}

func DesktopDeviceRotateHandler(ctx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := desktopID(c)
		if !ok {
			return
		}
		c.Header("Cache-Control", "no-store")
		token, err := desktopLogic(c, ctx).RotateDeviceToken(id)
		desktopResponse(c, gin.H{"token": token}, err)
	}
}

func desktopDevice(c *gin.Context, ctx *svc.ServiceContext) (models.DesktopUpdateDevice, bool) {
	c.Header("Cache-Control", "private, no-store")
	device, err := desktopLogic(c, ctx).Authenticate(c.GetHeader("X-Desktop-Update-Token"))
	if err == nil {
		return device, true
	}
	if errors.Is(err, logic.ErrDesktopTarget) {
		c.AbortWithStatus(http.StatusUnauthorized)
	} else {
		c.AbortWithStatus(http.StatusServiceUnavailable)
	}
	return device, false
}

func DesktopPollHandler(ctx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		device, ok := desktopDevice(c, ctx)
		if !ok {
			return
		}
		var req types.DesktopPollRequest
		if !bindDesktopRequest(c, &req) {
			return
		}
		release, err := desktopLogic(c, ctx).Poll(device, req)
		desktopResponse(c, release, err)
	}
}

func DesktopReportHandler(ctx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		device, ok := desktopDevice(c, ctx)
		if !ok {
			return
		}
		var req types.DesktopReportRequest
		if !bindDesktopRequest(c, &req) {
			return
		}
		desktopResponse(c, nil, desktopLogic(c, ctx).Report(device, req))
	}
}

func DesktopAssetHandler(ctx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		device, ok := desktopDevice(c, ctx)
		if !ok {
			return
		}
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		name := c.Param("file")
		release, err := desktopLogic(c, ctx).AssetRelease(device, id.String(), name)
		if errors.Is(err, logic.ErrDesktopTarget) {
			c.Status(http.StatusNotFound)
			return
		}
		if err != nil {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		if name == "latest.yml" {
			data, err := logic.DesktopManifest(release)
			if err != nil {
				c.Status(http.StatusInternalServerError)
				return
			}
			c.Data(http.StatusOK, "application/yaml", data)
			return
		}
		c.Header("Accept-Ranges", "bytes")
		download, err := logic.DesktopAsset(c.Request.Context(), release, name, c.GetHeader("Range"))
		if err != nil {
			var apiError smithy.APIError
			if errors.As(err, &apiError) && apiError.ErrorCode() == "InvalidRange" {
				c.Status(http.StatusRequestedRangeNotSatisfiable)
			} else {
				c.Status(http.StatusBadGateway)
			}
			return
		}
		defer download.Body.Close()
		c.Header("Content-Type", "application/octet-stream")
		if download.ContentLength != nil {
			c.Header("Content-Length", strconv.FormatInt(*download.ContentLength, 10))
		}
		if download.LastModified != nil {
			c.Header("Last-Modified", download.LastModified.In(time.UTC).Format(http.TimeFormat))
		}
		if contentRange := aws.ToString(download.ContentRange); contentRange != "" {
			c.Header("Content-Range", contentRange)
			c.Status(http.StatusPartialContent)
		} else {
			c.Status(http.StatusOK)
		}
		_, _ = io.Copy(c.Writer, download.Body)
	}
}
