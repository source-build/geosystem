package receiver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
)

const (
	ReceivePath    = "/system/openapi/update/receive"
	ReadReportPath = "/system/openapi/update/read"
)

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

var endpointPathPattern = regexp.MustCompile(`^/[A-Za-z0-9._~/-]+$`)

func ValidateAPIEndpoint(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || parsed.Opaque != "" || parsed.RawPath != "" || strings.ContainsAny(raw, "?#%") || (parsed.Port() != "" && parsed.Port() != "443") {
		return errors.New("总站API地址必须是无参数的公网HTTPS地址")
	}
	if strings.HasSuffix(strings.ToLower(parsed.Hostname()), ".local") || strings.EqualFold(parsed.Hostname(), "localhost") {
		return errors.New("总站API地址不能使用本地域名")
	}
	if ip := net.ParseIP(parsed.Hostname()); ip != nil && !publicIP(ip) {
		return errors.New("总站API地址不能指向内网")
	}
	prefix := strings.TrimSuffix(parsed.Path, "/")
	if prefix != "" && (!endpointPathPattern.MatchString(prefix) || path.Clean(prefix) != prefix) {
		return errors.New("总站API地址路径前缀无效")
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

func NewPinnedClient(ctx context.Context, endpoint string) (*http.Client, error) {
	if err := ValidateAPIEndpoint(endpoint); err != nil {
		return nil, err
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return nil, errors.New("总站API地址无效")
	}
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, parsed.Hostname())
	if err != nil || len(addresses) == 0 {
		return nil, errors.New("无法解析总站API地址")
	}
	for _, address := range addresses {
		if !publicIP(address.IP) {
			return nil, errors.New("总站API地址解析到非公网地址")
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
			return fmt.Errorf("总站API地址不允许重定向")
		},
	}, nil
}
