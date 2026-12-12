package devicehandler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/online/internal/logic/devicelogic"
	"sourcebuild.cn/code/microservices/online/internal/remotecontrol"
	"sourcebuild.cn/code/microservices/online/internal/svc"
	"sourcebuild.cn/code/microservices/online/internal/types/devicereq"
)

func CreateDeviceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req devicereq.CreateDeviceRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CreateDevice(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func UpdateDeviceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "无效的设备ID"})
			return
		}

		var req devicereq.UpdateDeviceRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).UpdateDevice(uint(id), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteDeviceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "无效的设备ID"})
			return
		}

		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).DeleteDevice(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func GetDeviceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if id == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "无效的设备ID"})
			return
		}

		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).GetDevice(id)
		fres.ResponseOtel(c, resp, err)
	}
}

func ListDeviceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req devicereq.ListDeviceRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).ListDevice(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func BindDeviceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "无效的设备ID"})
			return
		}

		var req devicereq.BindDeviceRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).BindDevice(uint(id), req, c.ClientIP())
		fres.ResponseOtel(c, resp, err)
	}
}

func UnbindDeviceHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "无效的设备ID"})
			return
		}

		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).UnbindDevice(uint(id))
		fres.ResponseOtel(c, resp, err)
	}
}

func GetDeviceAIWindowCountHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req devicereq.GetDeviceAIWindowCountRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).GetDeviceAIWindowCount(req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetWindowListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceCode := c.GetString("device_code")
		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).GetWindowList(deviceCode)
		fres.ResponseOtel(c, resp, err)
	}
}

func CreateWindowHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req devicereq.CreateWindowRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		deviceCode := c.GetString("device_code")
		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).CreateWindow(deviceCode, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetWindowDetailHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		deviceCode := c.GetString("device_code")
		windowID := c.Query("window_id")
		if windowID == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "缺少参数 window_id"})
			return
		}

		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).GetWindowDetail(deviceCode, windowID)
		fres.ResponseOtel(c, resp, err)
	}
}

func SetWindowSpecialDiagnosisHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
		var req devicereq.SetWindowSpecialDiagnosisRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "窗口设置参数无效"})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		userID, userErr := reqheader.ExtractUserId(c)
		platformID, platformErr := reqheader.ExtractPlatformId(c)
		if userErr != nil || platformErr != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "设置窗口身份无效"})
			return
		}
		identity := remotecontrol.Identity{UserID: userID, PlatformID: platformID}
		l := &devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}
		resp, err := l.SetWindowSpecialDiagnosis(identity, c.GetString("device_code"), req)
		fres.ResponseOtel(c, resp, err)
	}
}

func SetWindowProxyHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		var req devicereq.SetWindowProxyRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		deviceCode := c.Query("device_code")
		if deviceCode == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "缺少参数 device_code"})
			return
		}
		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).SetWindowProxy(deviceCode, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func RestartWindowHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
		var req devicereq.RestartWindowRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "参数错误,错误信息：" + err.Error()})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
			return
		}

		deviceCode := c.Query("device_code")
		if deviceCode == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "缺少参数 device_code"})
			return
		}
		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).RestartWindow(deviceCode, req.WindowID, req.Force)
		fres.ResponseOtel(c, resp, err)
	}
}

func DeleteWindowHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		var req devicereq.DeleteWindowRequest
		if err := c.ShouldBindUri(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "设备或窗口参数无效"})
			return
		}
		userID, userErr := reqheader.ExtractUserId(c)
		platformID, platformErr := reqheader.ExtractPlatformId(c)
		if userErr != nil || platformErr != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "删除窗口身份无效"})
			return
		}

		identity := remotecontrol.Identity{UserID: userID, PlatformID: platformID}
		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).DeleteWindow(identity, req)
		fres.ResponseOtel(c, resp, err)
	}
}

func GetWindowDataHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		windowID := c.Query("window_id")
		if windowID == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "缺少参数 window_id"})
			return
		}
		deviceCode := c.Query("device_code")
		if deviceCode == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "缺少参数 device_code"})
			return
		}
		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).GetWindowData(deviceCode, windowID)
		fres.ResponseOtel(c, resp, err)
	}
}

func RestartAppHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		deviceCode := c.Query("device_code")
		if deviceCode == "" {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "缺少参数 device_code"})
			return
		}
		var req devicereq.RestartAppRequest
		_ = c.ShouldBind(&req)
		resp, err := (&devicelogic.DeviceLogic{DB: svcCtx.DB.WithContext(c.Request.Context())}).RestartApp(deviceCode, req.Force)
		fres.ResponseOtel(c, resp, err)
	}
}
