package receiver

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/cache/rediskeys"
	"sourcebuild.cn/code/microservices/system/models"
)

var noncePattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

var bannerColorPattern = regexp.MustCompile(`^(primary|success|warning|danger|info|#[0-9a-fA-F]{6})$`)

func signedHeader(c *gin.Context, name string) (string, bool) {
	values := c.Request.Header.Values(name)
	returnValue := ""
	if len(values) == 1 {
		returnValue = values[0]
	}
	return returnValue, len(values) == 1 && returnValue != "" && !strings.Contains(returnValue, ",")
}

func Receive(c *gin.Context, pg *gorm.DB, config *Config) {
	if config == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": 10500, "err_msg": "客户通知接收未配置"})
		return
	}
	if c.Request.URL.EscapedPath() != ReceivePath || !strings.HasSuffix(config.ReceivePath, ReceivePath) {
		c.JSON(http.StatusBadRequest, gin.H{"code": 10400, "err_msg": "通知接收路径无效"})
		return
	}
	customerID, okCustomer := signedHeader(c, "X-Update-Customer-ID")
	keyID, okKey := signedHeader(c, "X-Update-Key-ID")
	timestamp, okTime := signedHeader(c, "X-Update-Timestamp")
	nonce, okNonce := signedHeader(c, "X-Update-Nonce")
	signatureText, okSignature := signedHeader(c, "X-Update-Signature")
	seconds, timeErr := strconv.ParseInt(timestamp, 10, 64)
	if !okCustomer || !okKey || !okTime || !okNonce || !okSignature || len(customerID) > 64 || keyID != config.KeyID || timeErr != nil || len(timestamp) > 12 || !noncePattern.MatchString(nonce) || len(signatureText) > 1024 || seconds < time.Now().Unix()-300 || seconds > time.Now().Unix()+300 {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 10400, "err_msg": "通知签名无效或已过期"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 65537))
	if err != nil || len(body) == 0 || len(body) > 65536 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 10400, "err_msg": "通知内容无效或过长"})
		return
	}
	hash := sha256.Sum256(body)
	canonical := strings.Join([]string{http.MethodPost, config.ReceivePath, customerID, keyID, timestamp, nonce, hex.EncodeToString(hash[:])}, "\n")
	digest := sha256.Sum256([]byte(canonical))
	signature, err := base64.StdEncoding.DecodeString(signatureText)
	if err != nil || rsa.VerifyPKCS1v15(config.PublicKey, crypto.SHA256, digest[:], signature) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 10400, "err_msg": "通知签名无效或已过期"})
		return
	}
	var notification Notification
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&notification) != nil || decoder.Decode(new(any)) != io.EOF || notification.ProtocolVersion != 3 || notification.CustomerID != customerID || len(notification.DeliveryID) == 0 || len(notification.DeliveryID) > 64 || len(notification.ReadToken) != 64 || len(notification.Title) == 0 || len(notification.Title) > 256 || len(notification.Content) == 0 || len(notification.Content) > 20000 || notification.PublishedAt.IsZero() {
		c.JSON(http.StatusBadRequest, gin.H{"code": 10400, "err_msg": "通知内容无效"})
		return
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 10400, "err_msg": "通知内容无效"})
		return
	}
	if notification.NotificationType == "version" {
		if notification.VersionCode == nil || *notification.VersionCode <= 0 || notification.Version == nil || len(*notification.Version) == 0 || len(*notification.Version) > 128 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 10400, "err_msg": "版本通知缺少版本信息"})
			return
		}
	} else if (notification.NotificationType != "announcement" && notification.NotificationType != "todo") || notification.VersionCode != nil || notification.Version != nil || fields["version_code"] != nil || fields["version"] != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 10400, "err_msg": "通知内容无效"})
		return
	}
	if fields["banner_enabled"] == nil || (!notification.BannerEnabled && (fields["banner_color"] != nil || fields["banner_expire_at"] != nil)) || (notification.BannerEnabled && notification.BannerColor != "" && !bannerColorPattern.MatchString(notification.BannerColor)) || (notification.BannerEnabled && notification.BannerExpireAt != nil && !notification.BannerExpireAt.After(notification.PublishedAt)) {
		c.JSON(http.StatusBadRequest, gin.H{"code": 10400, "err_msg": "通知顶部通知条配置无效"})
		return
	}
	if _, err = hex.DecodeString(notification.ReadToken); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 10400, "err_msg": "通知回报凭据无效"})
		return
	}
	used, err := fit.RDB.SetNX(c.Request.Context(), rediskeys.UpdateNotificationNonceKey(customerID, keyID, nonce), "1", 11*time.Minute).Result()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": 10500, "err_msg": "防重放服务不可用"})
		return
	}
	if !used {
		c.JSON(http.StatusConflict, gin.H{"code": 10400, "err_msg": "通知请求已使用"})
		return
	}
	item := models.CustomerReceivedNotification{
		CustomerID: customerID, DeliveryID: notification.DeliveryID, PayloadHash: hex.EncodeToString(hash[:]),
		ReadToken: notification.ReadToken, NotificationType: notification.NotificationType,
		VersionCode: notification.VersionCode, Version: notification.Version,
		Title: notification.Title, Content: notification.Content,
		BannerEnabled: notification.BannerEnabled, BannerColor: notification.BannerColor,
		BannerExpireAt: notification.BannerExpireAt, PublishedAt: notification.PublishedAt, ReportStatus: "idle",
	}
	if err = receiveAndDistribute(c.Request.Context(), pg, &item); err != nil {
		if errors.Is(err, errDeliveryContentConflict) {
			c.JSON(http.StatusConflict, gin.H{"code": 10400, "err_msg": "投递编号与原内容冲突"})
			return
		}
		flog.Error("保存并分发通知失败", zap.String("delivery_id", notification.DeliveryID), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"code": 10500, "err_msg": "保存并分发通知失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "delivery_id": notification.DeliveryID})
}
