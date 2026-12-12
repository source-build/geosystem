package seodiagnose

import (
	"errors"
	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"
	"net"
	"net/url"
	"strings"
)

func NormalizeURL(raw string) (string, string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) == 0 || len(raw) > 2048 {
		return "", "", errors.New("网址长度必须为1至2048")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u == nil {
		return "", "", errors.New("网址格式错误")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	if (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Opaque != "" {
		return "", "", errors.New("仅允许不含身份信息的HTTP网址")
	}
	host, err := idna.Lookup.ToASCII(strings.TrimSuffix(strings.ToLower(u.Hostname()), "."))
	if err != nil || net.ParseIP(host) != nil || !strings.Contains(host, ".") || len(host) > 253 {
		return "", "", errors.New("仅允许公共域名")
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return "", "", errors.New("域名格式错误")
		}
		for _, c := range label {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return "", "", errors.New("域名格式错误")
			}
		}
	}
	suffix, icann := publicsuffix.PublicSuffix(host)
	if !icann || host == suffix {
		return "", "", errors.New("仅允许公共注册域名")
	}
	for _, blocked := range []string{"localhost", "local", "internal", "test", "invalid", "example", "onion", "home.arpa"} {
		if host == blocked || strings.HasSuffix(host, "."+blocked) {
			return "", "", errors.New("不允许本地域名")
		}
	}
	port := u.Port()
	if port != "" && port != "80" && port != "443" {
		return "", "", errors.New("仅允许标准HTTP端口")
	}
	u.Host = host
	if port != "" && !(port == "80" && u.Scheme == "http" || port == "443" && u.Scheme == "https") {
		u.Host = net.JoinHostPort(host, port)
	}
	u.Fragment = ""
	if u.Path == "" {
		u.Path = "/"
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", "", errors.New("网址参数格式错误")
	}
	for k := range q {
		lower := strings.ToLower(k)
		if strings.HasPrefix(lower, "utm_") || lower == "gclid" || lower == "fbclid" || lower == "bd_vid" {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), host, nil
}

func officialHost(host, websiteHost string) bool {
	return host == websiteHost || strings.HasSuffix(host, "."+websiteHost)
}
