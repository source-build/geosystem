package publisher

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	ReceivePath    = "/system/openapi/update/receive"
	ReadReportPath = "/system/openapi/update/read"
)

var endpointPathPattern = regexp.MustCompile(`^/[A-Za-z0-9._~/-]+$`)

type Notification struct {
	ProtocolVersion  int        `json:"protocol_version"`
	DeliveryID       string     `json:"delivery_id"`
	CustomerID       string     `json:"customer_id"`
	ReadToken        string     `json:"read_token"`
	NotificationType string     `json:"notification_type"`
	VersionCode      *int64     `json:"version_code,omitempty"`
	Version          *string    `json:"version,omitempty"`
	Title            string     `json:"title"`
	Content          string     `json:"content"`
	BannerEnabled    bool       `json:"banner_enabled"`
	BannerColor      string     `json:"banner_color,omitempty"`
	BannerExpireAt   *time.Time `json:"banner_expire_at,omitempty"`
	PublishedAt      time.Time  `json:"published_at"`
}

var bannerColorPattern = regexp.MustCompile(`^(primary|success|warning|danger|info|#[0-9a-fA-F]{6})$`)

func ValidateBannerColor(enabled bool, color string) error {
	if !enabled && color != "" {
		return errors.New("未开启顶部通知条时不能填写颜色")
	}
	if enabled && color != "" && !bannerColorPattern.MatchString(color) {
		return errors.New("顶部通知条颜色无效")
	}
	return nil
}

func ValidateBannerExpiry(enabled bool, expireAt *time.Time) error {
	if !enabled && expireAt != nil {
		return errors.New("未开启顶部通知条时不能填写展示截止时间")
	}
	if enabled && expireAt != nil && !expireAt.After(time.Now()) {
		return errors.New("顶部通知条展示截止时间必须晚于当前时间")
	}
	return nil
}

type Client struct {
	httpClient *http.Client
	allowLocal bool
}

func NewClient() *Client {
	return &Client{}
}

func ValidateBaseURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || strings.ContainsAny(raw, "?#") || (parsed.Path != "" && parsed.Path != "/") || (parsed.Port() != "" && parsed.Port() != "443") {
		return errors.New("客户地址必须是无路径、无凭据的 HTTPS 域名")
	}
	if strings.HasSuffix(strings.ToLower(parsed.Hostname()), ".local") || strings.EqualFold(parsed.Hostname(), "localhost") {
		return errors.New("客户地址不能使用本地域名")
	}
	if ip := net.ParseIP(parsed.Hostname()); ip != nil && !publicIP(ip) {
		return errors.New("客户地址不能指向内网")
	}
	return nil
}

func ValidateAPIEndpoint(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.User != nil || parsed.Opaque != "" || parsed.RawPath != "" || strings.ContainsAny(raw, "?#%") {
		return errors.New("API接口地址必须是无参数的HTTPS地址")
	}
	prefix := strings.TrimSuffix(parsed.Path, "/")
	if prefix != "" && (!endpointPathPattern.MatchString(prefix) || path.Clean(prefix) != prefix) {
		return errors.New("API接口地址路径前缀无效")
	}
	if err := ValidateBaseURL(parsed.Scheme + "://" + parsed.Host); err != nil {
		return fmt.Errorf("API接口地址无效: %w", err)
	}
	return nil
}

func publicIP(ip net.IP) bool {
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return false
	}
	if ipv4 := ip.To4(); ipv4 != nil {
		for _, cidr := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "198.18.0.0/15", "224.0.0.0/4", "240.0.0.0/4"} {
			_, network, _ := net.ParseCIDR(cidr)
			if network.Contains(ipv4) {
				return false
			}
		}
	}
	return true
}

func (c *Client) Send(ctx context.Context, apiEndpoint, keyID, encryptedPrivateKey string, notification Notification) (int, error) {
	if !c.allowLocal {
		if err := ValidateAPIEndpoint(apiEndpoint); err != nil {
			return 0, err
		}
	}
	endpoint, err := url.Parse(apiEndpoint)
	if err != nil || !strings.HasSuffix(endpoint.Path, ReceivePath) {
		return 0, errors.New("通知接口地址不是固定接收路由")
	}
	if notification.ProtocolVersion != 3 || notification.CustomerID == "" || notification.DeliveryID == "" || keyID == "" || notification.Title == "" || notification.Content == "" || notification.PublishedAt.IsZero() {
		return 0, errors.New("通知参数无效")
	}
	if notification.NotificationType == "version" {
		if notification.VersionCode == nil || *notification.VersionCode <= 0 || notification.Version == nil || *notification.Version == "" {
			return 0, errors.New("版本通知缺少版本信息")
		}
	} else if (notification.NotificationType != "announcement" && notification.NotificationType != "todo") || notification.VersionCode != nil || notification.Version != nil {
		return 0, errors.New("通知类型或版本信息无效")
	}
	if err := ValidateBannerColor(notification.BannerEnabled, notification.BannerColor); err != nil {
		return 0, err
	}
	if err := ValidateBannerExpiry(notification.BannerEnabled, notification.BannerExpireAt); err != nil {
		return 0, err
	}
	private, err := DecryptPrivateKey(encryptedPrivateKey)
	if err != nil {
		return 0, err
	}
	body, err := json.Marshal(notification)
	if err != nil {
		return 0, err
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonceBytes := make([]byte, 16)
	if _, err = rand.Read(nonceBytes); err != nil {
		return 0, err
	}
	nonce := hex.EncodeToString(nonceBytes)
	hash := sha256.Sum256(body)
	canonical := strings.Join([]string{http.MethodPost, endpoint.EscapedPath(), notification.CustomerID, keyID, timestamp, nonce, hex.EncodeToString(hash[:])}, "\n")
	digest := sha256.Sum256([]byte(canonical))
	signed, err := rsa.SignPKCS1v15(rand.Reader, private, crypto.SHA256, digest[:])
	if err != nil {
		return 0, err
	}
	signature := base64.StdEncoding.EncodeToString(signed)

	requestCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, apiEndpoint, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Update-Customer-ID", notification.CustomerID)
	req.Header.Set("X-Update-Key-ID", keyID)
	req.Header.Set("X-Update-Timestamp", timestamp)
	req.Header.Set("X-Update-Nonce", nonce)
	req.Header.Set("X-Update-Signature", signature)

	client := c.httpClient
	if client == nil {
		client, err = pinnedClient(requestCtx, apiEndpoint)
		if err != nil {
			return 0, err
		}
	}
	response, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return response.StatusCode, fmt.Errorf("客户返回 HTTP %d", response.StatusCode)
	}
	var ack struct {
		Code       int    `json:"code"`
		DeliveryID string `json:"delivery_id"`
	}
	decoder := json.NewDecoder(io.LimitReader(response.Body, 4096))
	if err = decoder.Decode(&ack); err != nil || ack.Code != 0 || ack.DeliveryID != notification.DeliveryID {
		return response.StatusCode, errors.New("客户回执无效")
	}
	return response.StatusCode, nil
}

func pinnedClient(ctx context.Context, apiEndpoint string) (*http.Client, error) {
	parsed, err := url.Parse(apiEndpoint)
	if err != nil {
		return nil, errors.New("客户地址无效")
	}
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, parsed.Hostname())
	if err != nil || len(addresses) == 0 {
		return nil, errors.New("无法解析客户地址")
	}
	for _, address := range addresses {
		if !publicIP(address.IP) {
			return nil, errors.New("客户地址解析到非公网地址")
		}
	}
	selected := net.JoinHostPort(addresses[0].IP.String(), "443")
	transport := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, selected)
		},
		TLSHandshakeTimeout: 5 * time.Second,
		DisableKeepAlives:   true,
	}
	return &http.Client{
		Timeout:   10 * time.Second,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return errors.New("不允许客户地址重定向")
		},
	}, nil
}
