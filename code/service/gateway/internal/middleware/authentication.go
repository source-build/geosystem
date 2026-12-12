package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/dromara/carbon/v2"
	"github.com/gin-gonic/gin"
	"github.com/goccy/go-json"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"
	"google.golang.org/grpc/status"
	"sourcebuild.cn/code/microservices/gateway/consts/bizcode"
	"sourcebuild.cn/code/microservices/gateway/internal/types"
	"sourcebuild.cn/code/microservices/internal/env"
	"sourcebuild.cn/code/microservices/internal/pb/authenticationpb"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/utils/cryptoutil"
	"sourcebuild.cn/code/microservices/internal/utils/funcutil"
)

var sg singleflight.Group

var cipher *cryptoutil.AESCipher

var namespace = strings.ToUpper(os.Getenv("NAMESPACE"))

type JwtOptions struct {
	*jwt.RegisteredClaims
	Tid  string `json:"tid,omitempty"`
	Aexp int64  `json:"aexp,omitempty"`
}

type AuthMiddleware struct {
}

func NewAuthMiddleware() *AuthMiddleware {
	return &AuthMiddleware{}
}

func (m *AuthMiddleware) Handler() gin.HandlerFunc {
	aesCipher, err := cryptoutil.NewAESCipher(os.Getenv("AES_SENSITIVE_DATA"))
	if err != nil {
		panic(err)
	}
	cipher = aesCipher

	return func(c *gin.Context) {
		c.Request.Header.Del("USER_ID")
		c.Request.Header.Del("PLATFORM_ID")
		c.Request.Header.Del("TENANT_ID")
		c.Request.Header.Set("REMOTE_IP", c.ClientIP())

		if !m.isPublicRoute(c) {
			return
		}

		if !m.validateToken(c) {
			return
		}

		if !m.checkRBACPermission(c) {
			return
		}

		c.Next()
	}
}

func (m *AuthMiddleware) isPublicRoute(c *gin.Context) bool {
	reqPath := c.Request.URL.Path

	if reqPath == "/" {
		c.AbortWithStatus(http.StatusNotFound)
		return false
	}

	pathUrl := strings.Split(strings.Trim(reqPath, "/"), "/")
	if len(pathUrl) < 2 {
		c.AbortWithStatus(http.StatusNotFound)
		return false
	}

	if val, ok := c.Get("openapiVerify"); ok && val == "OK" {
		c.Next()
		return false
	}

	commonPath := pathUrl[viper.GetInt("common.item")]
	if commonPath == viper.GetString("common.name") {
		c.Next()
		return false
	}

	privacyDirs := viper.GetStringSlice("PrivacyDirs")
	for _, s := range privacyDirs {
		if s == pathUrl[0] {
			c.AbortWithStatusJSON(http.StatusNotFound, fres.ResponseOK{
				Code: 0,
				Msg:  "访问的资源不存在",
			})
			return false
		}
	}

	return true
}

func (m *AuthMiddleware) validateToken(c *gin.Context) bool {
	auth := c.GetHeader("Authorization")
	t := strings.Split(auth, " ")
	if len(t) > 1 {
		auth = t[1]
	} else {
		c.AbortWithStatusJSON(http.StatusBadRequest, fres.ResponseErr{
			Code:   bizcode.StatusNotToken,
			ErrMsg: "登录过期，请重新登录",
		})
		return false
	}

	if auth == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, fres.ResponseErr{
			Code:   bizcode.StatusNotToken,
			ErrMsg: "请求凭证不能为空",
		})
		return false
	}

	jwtContent, err := jwt.ParseWithClaims(auth, &JwtOptions{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(viper.GetString("jwt.signing")), nil
	})
	if err != nil {
		if strings.Index(err.Error(), "token is expired") == -1 {
			authCheckFailResponse(c, bizcode.StatusInvalidToken, "无效的登录凭证")
			return false
		}

		if c.Request.URL.Path == "/online/sse/connect" {
			authCheckFailResponse(c, bizcode.StatusInvalidToken, "登录凭证过期")
			return false
		}

		return m.handleExpiredToken(c, jwtContent, auth)
	}

	return m.handleValidToken(c, jwtContent, auth)
}

func (m *AuthMiddleware) handleExpiredToken(c *gin.Context, jwtContent *jwt.Token, auth string) bool {
	claims, ok := jwtContent.Claims.(*JwtOptions)
	if !ok {
		authCheckFailResponse(c, bizcode.StatusInvalidToken, "无效的登录凭证")
		return false
	}

	if claims.Aexp > 0 && claims.Aexp < time.Now().Unix() {
		authCheckFailResponse(c, bizcode.StatusAccountExpired, "账号过期，请重新登录")
		return false
	}

	idContent, err := cipher.CBCDecryptFromBase64(claims.ID)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, fres.ResponseErr{
			Type:   0,
			ErrMsg: "访问的资源不存在",
		})
		return false
	}

	content := strings.Split(string(idContent), "-")
	if len(content) < 3 {
		authCheckFailResponse(c, bizcode.StatusInvalidToken, "无效的令牌")
		return false
	}

	envType := content[0]
	userId := content[1]
	platformId := content[2]
	var tenantId string
	if len(content) > 3 {
		c.Request.Header.Set("TENANT_ID", content[3])
		tenantId = content[3]
	}

	curTokenMd5 := fit.MD5encryption(auth)

	var notOldToken bool

	do, err, _ := sg.Do(curTokenMd5, func() (interface{}, error) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second*10)
		defer cancel()

		authRedisKey := strings.Join([]string{namespace, "USER", "LA", userId, envType}, ":")

		if viper.GetBool("service.singleDeviceOnline") {
			oldTokenMd5, err := fit.RDB.Get(ctx, authRedisKey).Result()
			if err != nil {
				if errors.Is(err, redis.Nil) {
					return nil, errors.New("登录状态过期，请重新登录")
				}
				return nil, err
			}

			if ok := m.singleDeviceOnline(c, userId, envType, curTokenMd5, oldTokenMd5); !ok {
				return nil, errors.New("登录失效,登录凭证过期")
			}
		}

		var reissueOldToken string

		if !viper.GetBool("service.singleDeviceOnline") {
			isOldToken, err := fit.RDB.HExists(ctx, authRedisKey, curTokenMd5).Result()
			if err != nil {
				return nil, errors.New("服务异常")
			}

			if !isOldToken {
				notOldToken = true
				return nil, errors.New("登录失效,登录凭证过期")
			}

			reissueOldToken = curTokenMd5
		}

		if platformId == "1" || platformId == "3" {
			if err = m.checkTenantExpire(ctx, tenantId); err != nil {
				return nil, err
			}
		}

		conn, err := frpc.NewClient("user")
		if err != nil {
			flog.Error("", zap.Error(err))
			return nil, err
		}
		defer conn.Close()

		return userpb.NewRenewalLoginClient(conn).ReissueToken(ctx, &userpb.ReissueTokenRequest{
			EnvType:    envType,
			UserId:     userId,
			PlatformId: platformId,
			OldToken:   reissueOldToken,
			TenantId:   tenantId,
			ExpireTime: claims.Aexp,
		})
	})
	if err != nil {
		if notOldToken {
			authCheckFailResponse(c, bizcode.StatusTokenCacheExpire, err.Error())
		} else {
			authCheckFailResponse(c, bizcode.StatusAuthenticationInvalid, err.Error())
		}
		return false
	}

	reissueTokenResponse, ok := do.(*userpb.ReissueTokenResponse)
	if !ok {
		authCheckFailResponse(c, bizcode.StatusAuthenticationFailed, "请重新登录")
		return false
	}

	if reissueTokenResponse.Token == "" {
		authCheckFailResponse(c, bizcode.StatusLoginExpire, "登录失效，重新签发令牌失败")
		return false
	}

	env.Then(env.Development, func() {
		fmt.Println("[续约Token] 续约成功", carbon.Now().ToDateTimeString(), "用户id:", userId, "原始token:", curTokenMd5, "新签发token:", fit.MD5encryption(reissueTokenResponse.Token))
	})

	c.Writer.Header().Add("Renewal", reissueTokenResponse.Token)

	c.Request.Header.Set("USER_ID", userId)
	c.Request.Header.Set("PLATFORM_ID", platformId)
	c.Set("RBAC_PlatformID", string(platformId[0]))

	return true
}

func (m *AuthMiddleware) handleValidToken(c *gin.Context, jwtContent *jwt.Token, auth string) bool {
	claims, ok := jwtContent.Claims.(*JwtOptions)
	if !ok {
		authCheckFailResponse(c, bizcode.StatusInvalidToken, "无效的登录凭证")
		return false
	}

	if claims.Aexp > 0 && claims.Aexp < time.Now().Unix() {
		authCheckFailResponse(c, bizcode.StatusAccountExpired, "账号过期，请重新登录")
		return false
	}

	idContent, err := cipher.CBCDecryptFromBase64(claims.ID)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, fres.ResponseErr{
			Type:   0,
			ErrMsg: "访问的资源不存在",
		})
		return false
	}

	content := strings.Split(string(idContent), "-")
	if len(content) < 3 {
		authCheckFailResponse(c, bizcode.StatusInvalidToken, "无效的令牌")
		return false
	}

	envType := content[0]
	userId := content[1]
	platformId := content[2]
	var tenantId string
	if claims.Tid != "" || len(content) > 3 {
		tenantId = funcutil.IfElse(claims.Tid != "", claims.Tid, content[3])
		c.Request.Header.Set("TENANT_ID", tenantId)
	}

	curTokenMd5 := fit.MD5encryption(auth)

	authRedisKey := strings.Join([]string{namespace, "USER", "LA", userId, envType}, ":")

	if viper.GetBool("service.singleDeviceOnline") {
		oldTokenMd5, err := fit.RDB.Get(c.Request.Context(), authRedisKey).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				authCheckFailResponse(c, bizcode.StatusAuthenticationInvalid, "登录失效")
				return false
			}

			authCheckFailResponse(c, fres.StatusInternalErr, "服务异常")
			return false
		}

		if ok = m.singleDeviceOnline(c, userId, envType, curTokenMd5, oldTokenMd5); !ok {
			return false
		}
	}

	if !viper.GetBool("service.singleDeviceOnline") {
		isOldToken, err := fit.RDB.HExists(c.Request.Context(), authRedisKey, curTokenMd5).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				authCheckFailResponse(c, bizcode.StatusAuthenticationInvalid, "登录失效,登录凭证过期")
				return false
			}

			authCheckFailResponse(c, fres.StatusInternalErr, "服务异常")
			return false
		}

		if !isOldToken {
			authCheckFailResponse(c, bizcode.StatusAuthenticationInvalid, "登录失效,登录凭证过期")
			return false
		}
	}

	c.Request.Header.Set("USER_ID", userId)
	c.Request.Header.Set("PLATFORM_ID", platformId)
	c.Set("RBAC_PlatformID", string(platformId[0]))

	return true
}

func (m *AuthMiddleware) checkTenantExpire(ctx context.Context, tenantId string) error {
	if tenantId == "" {
		return nil
	}

	tiKey := strings.Join([]string{namespace, "USER", "TI", tenantId}, ":")
	tenantExpire, err := fit.RDB.HGet(ctx, tiKey, "ex").Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil
		}
		return err
	}

	if tenantExpire == "" {
		return nil
	}

	tenantExpireInt, err := strconv.ParseInt(tenantExpire, 10, 64)
	if err != nil {
		return fmt.Errorf("无法登录，所属租户过期时间格式错误")
	}

	if time.Now().Unix() > tenantExpireInt {
		return fmt.Errorf("你所属的租户主账户异常（可能被禁用或账号已过期），无法继续使用，请联系管理员处理")
	}

	return nil
}

func (m *AuthMiddleware) singleDeviceOnline(c *gin.Context, userId, envType, curTokenMd5, oldTokenMd5 string) bool {
	if curTokenMd5 != oldTokenMd5 {
		ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second*10)
		defer cancel()

		liKey := strings.Join([]string{namespace, "USER", "LI", userId, envType}, ":")
		loginLogId, err := fit.RDB.HGet(c.Request.Context(), liKey, "logId").Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				authCheckFailResponse(c, fres.StatusInternalErr, "登录失效")
				return false
			}

			authCheckFailResponse(c, fres.StatusInternalErr, "服务异常")
			return false
		}

		logId, err := strconv.ParseInt(loginLogId, 10, 64)
		if err != nil {
			authCheckFailResponse(c, fres.StatusInternalErr, "登录失败，用户登录信息解析失败")
			return false
		}

		conn, err := frpc.NewClient("user")
		if err != nil {
			flog.Error("", zap.Error(err))
			authCheckFailResponse(c, fres.StatusInternalErr, "操作失败,外部服务错误")
			return false
		}
		defer conn.Close()

		sourceRecordResult, err := userpb.NewLoginInfoClient(conn).GetLoginRecord(ctx, &userpb.LoginRecordRequest{Id: uint64(logId)})
		if err != nil {
			flog.Error("rpc服务发生错误", zap.Error(err))
			authCheckFailResponse(c, fres.StatusInternalErr, status.Convert(err).Message())
			return false
		}

		var recordResult types.LoginRecord
		if err := json.Unmarshal(sourceRecordResult.Result, &recordResult); err != nil {
			authCheckFailResponse(c, fres.StatusInternalErr, "操作失败,外部服务错误")
			return false
		}

		sourceDeviceResult, err := userpb.NewLoginInfoClient(conn).GetLoginDevice(ctx, &userpb.LoginDeviceRequest{Id: uint64(recordResult.DeviceId)})
		if err != nil {
			flog.Error("", zap.Error(err))
			authCheckFailResponse(c, fres.StatusInternalErr, "操作失败,外部服务错误")
			return false
		}

		if sourceDeviceResult.Code != 0 {
			authCheckFailResponse(c, bizcode.StatusAuthenticationInvalid, "登录失效")
			return false
		}

		var loginDeviceResult types.LoginDeviceManage
		if err := json.Unmarshal(sourceDeviceResult.Result, &loginDeviceResult); err != nil {
			authCheckFailResponse(c, fres.StatusInternalErr, "操作失败,外部服务错误")
			return false
		}

		c.AbortWithStatusJSON(http.StatusBadRequest, fres.ResponseErr{
			Type:   1,
			Code:   bizcode.StatusAccountElsewhereLogin,
			ErrMsg: "账户在别处登录",
			Result: fit.H{
				"ip":          recordResult.Ip,
				"place":       recordResult.Place,
				"device_name": loginDeviceResult.DeviceName,
				"device_type": recordResult.DeviceType,
				"login_time":  recordResult.CreatedAt.Format("2006-01-02 15:04:05"),
			},
		})

		return false
	}

	if viper.GetBool("IPVerification") {
		remoteIp := c.ClientIP()
		if remoteIp == "" {
			remoteIp = c.RemoteIP()
		}

		liKey := strings.Join([]string{namespace, "USER", "LI", userId, envType}, ":")
		loginIp, err := fit.RDB.HGet(c.Request.Context(), liKey, "ip").Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				authCheckFailResponse(c, fres.StatusInternalErr, "登录失效")
				return false
			}

			authCheckFailResponse(c, fres.StatusInternalErr, "服务异常")
			return false
		}

		if loginIp == "" {
			authCheckFailResponse(c, fres.StatusInternalErr, "登录失败，用户登录信息解析失败")
			return false
		}

		if loginIp != remoteIp {
			authCheckFailResponse(c, bizcode.StatusIPHasChanged, "检测到你的IP发生改变，为了你的账号安全，请重新登录")
			return false
		}
	}

	return true
}

func (m *AuthMiddleware) checkRBACPermission(c *gin.Context) bool {
	authConn, err := frpc.NewClient("authentication")
	if err != nil {
		flog.Error("", zap.Error(err))
		c.AbortWithStatusJSON(http.StatusInternalServerError, fres.ResponseErr{
			Type:   0,
			Code:   fres.StatusInternalErr,
			ErrMsg: "认证中心离线",
		})
		return false
	}
	defer authConn.Close()

	var sub string
	if c.GetString("RBAC_PlatformID") == "2" {
	} else if c.GetString("RBAC_PlatformID") == "3" {
		sub = "tu"
	} else {
		sub = c.Request.Header.Get("USER_ID")
	}

	r := authenticationpb.NewRoutePermissionClient(authConn)
	ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second*5)
	defer cancel()
	enforceResult, err := r.Enforce(ctx, &authenticationpb.EnforceRequest{
		Sub: sub,
		Obj: c.Request.URL.Path,
		Act: c.Request.Method,
	})
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, fres.ResponseErr{
			Type:   0,
			Code:   bizcode.StatusAuthenticationFailed,
			ErrMsg: "认证中心服务异常",
		})
		return false
	}

	if enforceResult.Code != fres.StatusOK {
		c.AbortWithStatusJSON(http.StatusBadRequest, fres.ResponseErr{
			Type:   0,
			Code:   bizcode.StatusAuthenticationFailed,
			ErrMsg: "此操作需要更高的权限",
		})
		return false
	}

	return true
}

func authCheckFailResponse(c *gin.Context, code int, msg string) {
	c.AbortWithStatusJSON(http.StatusBadRequest, fres.ResponseErr{
		Type:   0,
		Code:   code,
		ErrMsg: msg,
	})
}
