package commonlogic

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/internal/reqheader"
	"sourcebuild.cn/code/microservices/user/api/internal/svc"
	"sourcebuild.cn/code/microservices/user/api/internal/types/captchareq"
	"sourcebuild.cn/code/microservices/user/common/cache/rediskeys"
)

const (
	defaultCanvasWidth       = 300
	defaultChallengeTTL      = 2 * time.Minute
	defaultTokenTTL          = 2 * time.Minute
	defaultMaxVerifyAttempts = 5
	defaultInitWindow        = 10 * time.Minute
	defaultInitMaxCount      = 30
	defaultInitInterval      = 2 * time.Second
	defaultOffsetTolerance   = 2
)

const verifyChallengeScript = `
local key = KEYS[1]
if redis.call('EXISTS', key) == 0 then
    return -1
end
if redis.call('HGET', key, 'purpose') ~= ARGV[1] then
    return -2
end
if redis.call('HGET', key, 'ip') ~= ARGV[2] then
    return -2
end
local expected = tonumber(redis.call('HGET', key, 'expected_x'))
local actual = tonumber(ARGV[3])
local tolerance = tonumber(ARGV[4])
local attempts = tonumber(redis.call('HGET', key, 'attempts') or '0')
local maxAttempts = tonumber(ARGV[5])
local traceValid = ARGV[6] == '1'
if not expected or not actual then
    return -3
end
if not traceValid or math.abs(expected - actual) > tolerance then
    attempts = redis.call('HINCRBY', key, 'attempts', 1)
    if attempts >= maxAttempts then
        redis.call('DEL', key)
        return -4
    end
    return 0
end
redis.call('DEL', key)
return 1
`

type CaptchaLogic struct {
	Svc *svc.ServiceContext
}

// LoginCaptchaEnabledStatus 返回账号密码登录验证码是否启用。
func (l *CaptchaLogic) LoginCaptchaEnabledStatus() (any, error) {
	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
		Result: fit.H{
			"enabled": viper.GetBool("captcha.login.enabled"),
		},
	}, nil
}

// Init 创建一次登录滑块挑战。正确答案只保存在 Redis，不返回给客户端。
func (l *CaptchaLogic) Init(request captchareq.InitRequest, c *gin.Context) (any, error) {
	if !viper.GetBool("captcha.login.enabled") {
		return fres.ClientErrResp(fres.StatusClientErr, "登录验证码未启用")
	}
	if l.Svc == nil || l.Svc.Redis == nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "验证码服务不可用")
	}

	ctx := c.Request.Context()
	ip := captchaRequestIP(c)
	if ip == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "无法识别客户端地址")
	}

	initWindow := configDuration("captcha.login.init_window_seconds", defaultInitWindow)
	initMaxCount := configInt("captcha.login.init_max_count", defaultInitMaxCount)
	initInterval := configDuration("captcha.login.init_interval_seconds", defaultInitInterval)

	cooldownKey := rediskeys.NewUserLogin().CaptchaInitCooldown(request.Purpose, ip)
	allowed, err := l.Svc.Redis.SetNX(ctx, cooldownKey, "1", initInterval).Result()
	if err != nil {
		flog.Error("captcha init cooldown failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "验证码加载失败")
	}
	if !allowed {
		return fres.ClientErrResp(fres.StatusClientErr, "操作过于频繁，请稍后再试")
	}

	countKey := rediskeys.NewUserLogin().CaptchaInitRate(request.Purpose, ip)
	count, err := l.Svc.Redis.Incr(ctx, countKey).Result()
	if err != nil {
		flog.Error("captcha init rate failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "验证码加载失败")
	}
	if count == 1 {
		if err = l.Svc.Redis.Expire(ctx, countKey, initWindow).Err(); err != nil {
			flog.Error("captcha init rate expiry failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "验证码加载失败")
		}
	}
	if count > int64(initMaxCount) {
		return fres.ClientErrResp(fres.StatusClientErr, "验证码请求过于频繁，请稍后再试")
	}

	backgroundImage, err := loadCaptchaImage(ctx)
	if err != nil {
		flog.Error("captcha image load failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "验证码图片获取失败")
	}

	canvasWidth := request.CanvasWidth
	if canvasWidth == 0 {
		canvasWidth = defaultCanvasWidth
	}
	minX, maxX := 80, canvasWidth-80
	if maxX <= minX {
		return fres.ClientErrResp(fres.StatusClientErr, "验证码尺寸不合法")
	}

	challengeID, err := randomString(32)
	if err != nil {
		flog.Error("captcha challenge generation failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "验证码加载失败")
	}
	expectedX := captchaExpectedX(challengeID, minX, maxX)

	challengeKey := rediskeys.NewUserLogin().CaptchaChallenge(request.Purpose, challengeID)
	challengeTTL := configDuration("captcha.login.challenge_expire_seconds", defaultChallengeTTL)
	pipe := l.Svc.Redis.TxPipeline()
	pipe.HSet(ctx, challengeKey,
		"purpose", request.Purpose,
		"ip", ip,
		"expected_x", expectedX,
		"attempts", 0,
		"canvas_width", canvasWidth,
	)
	pipe.Expire(ctx, challengeKey, challengeTTL)
	if _, err = pipe.Exec(ctx); err != nil {
		flog.Error("captcha challenge save failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "验证码加载失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "操作成功",
		Result: fit.H{
			"challenge_id":     challengeID,
			"canvas_width":     canvasWidth,
			"background_image": backgroundImage,
			"expires_in":       int(challengeTTL.Seconds()),
		},
	}, nil
}

// Verify 校验拖动位置并签发一次性 captcha token。
func (l *CaptchaLogic) Verify(request captchareq.VerifyRequest, c *gin.Context) (any, error) {
	if !viper.GetBool("captcha.login.enabled") {
		return fres.ClientErrResp(fres.StatusClientErr, "登录验证码未启用")
	}
	if l.Svc == nil || l.Svc.Redis == nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "验证码服务不可用")
	}

	ctx := c.Request.Context()
	ip := captchaRequestIP(c)
	if ip == "" {
		return fres.ClientErrResp(fres.StatusClientErr, "无法识别客户端地址")
	}

	challengeKey := rediskeys.NewUserLogin().CaptchaChallenge(request.Purpose, request.ChallengeID)
	challenge, err := l.Svc.Redis.HGetAll(ctx, challengeKey).Result()
	if err != nil {
		flog.Error("captcha challenge load failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "验证码验证失败")
	}
	canvasWidth := defaultCanvasWidth
	if value, parseErr := strconv.Atoi(challenge["canvas_width"]); parseErr == nil && value > 0 {
		canvasWidth = value
	}
	maxAttempts := configInt("captcha.login.max_verify_attempts", defaultMaxVerifyAttempts)
	tolerance := configInt("captcha.login.offset_tolerance", defaultOffsetTolerance)
	traceValid := validateCaptchaTrace(request.Trace, request.OffsetX, canvasWidth, tolerance)
	result, err := l.Svc.Redis.Eval(ctx, verifyChallengeScript, []string{challengeKey}, request.Purpose, ip, request.OffsetX, tolerance, maxAttempts, boolToLua(traceValid)).Int()
	if err != nil {
		flog.Error("captcha challenge verify failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "验证码验证失败")
	}

	switch result {
	case 1:
		token, err := randomString(32)
		if err != nil {
			flog.Error("captcha token generation failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "验证码验证失败")
		}
		tokenKey := rediskeys.NewUserLogin().CaptchaToken(request.Purpose, hashToken(token))
		tokenTTL := configDuration("captcha.login.token_expire_seconds", defaultTokenTTL)
		if err = l.Svc.Redis.Set(ctx, tokenKey, ip, tokenTTL).Err(); err != nil {
			flog.Error("captcha token save failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, "验证码验证失败")
		}
		return fres.ResponseOK{
			Code: fres.StatusOK,
			Msg:  "验证成功",
			Result: fit.H{
				"captcha_token": token,
				"expires_in":    int(tokenTTL.Seconds()),
			},
		}, nil
	case 0:
		return fres.ClientErrResp(fres.StatusClientErr, "验证失败，正在重新加载")
	case -1:
		return fres.ClientErrResp(fres.StatusClientErr, "验证码已过期，请重新获取")
	case -2:
		return fres.ClientErrResp(fres.StatusClientErr, "验证码无效，请重新获取")
	case -4:
		return fres.ClientErrResp(fres.StatusClientErr, "验证次数过多，正在重新加载")
	default:
		return fres.ClientErrResp(fres.StatusClientErr, "验证码参数无效")
	}
}

func validateCaptchaTrace(trace []captchareq.TracePoint, offsetX, canvasWidth, tolerance int) bool {
	const (
		minPoints      = 4
		maxPoints      = 120
		minDurationMs  = 80
		maxDurationMs  = 20 * 1000
		maxPointJump   = 120
		maxStartOffset = 20
	)
	if len(trace) < minPoints || len(trace) > maxPoints || canvasWidth <= 0 {
		return false
	}

	first := trace[0]
	last := trace[len(trace)-1]
	if first[0] < 0 || first[0] > canvasWidth || last[0] < 0 || last[0] > canvasWidth {
		return false
	}
	if first[0] > maxStartOffset || last[0] < 0 || absInt(last[0]-offsetX) > tolerance {
		return false
	}
	if last[2] < minDurationMs || last[2] > maxDurationMs {
		return false
	}

	forwardDistance := 0
	backwardDistance := 0
	for index := 0; index < len(trace); index++ {
		point := trace[index]
		if point[0] < 0 || point[0] > canvasWidth || point[1] < 0 || point[1] > 180 || point[2] < 0 {
			return false
		}
		if index == 0 {
			continue
		}
		previous := trace[index-1]
		if point[2] <= previous[2] || absInt(point[0]-previous[0]) > maxPointJump {
			return false
		}
		delta := point[0] - previous[0]
		if delta >= 0 {
			forwardDistance += delta
		} else {
			backwardDistance -= delta
		}
	}
	return last[0] > first[0] && forwardDistance > backwardDistance
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func boolToLua(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

func captchaRequestIP(c *gin.Context) string {
	ip := reqheader.RemoteIp(c)
	if ip == "" {
		ip = c.ClientIP()
	}
	return ip
}

func configInt(key string, fallback int) int {
	value := viper.GetInt(key)
	if value <= 0 {
		return fallback
	}
	return value
}

func configDuration(key string, fallback time.Duration) time.Duration {
	seconds := configInt(key, int(fallback/time.Second))
	return time.Duration(seconds) * time.Second
}

func randomString(size int) (string, error) {
	data := make([]byte, size)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return hex.EncodeToString(data), nil
}

func captchaExpectedX(seed string, min, max int) int {
	var hash uint32 = 2166136261
	for i := 0; i < len(seed); i++ {
		hash ^= uint32(seed[i])
		hash *= 16777619
	}
	return min + int(hash%uint32(max-min+1))
}

func hashToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}
