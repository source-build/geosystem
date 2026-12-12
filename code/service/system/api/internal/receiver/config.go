package receiver

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"net/url"
	"path"
	"strings"

	"github.com/spf13/viper"
)

type MainStationConfig struct {
	KeyID           string
	PublicKey       *rsa.PublicKey
	MainAPIEndpoint string
}

type Config struct {
	MainStationConfig
	ReceivePath string
}

func LoadMainStationConfig() (*MainStationConfig, error) {
	values := viper.GetStringMapString("main_station")
	keyID := strings.TrimSpace(values["key_id"])
	keyBase64 := strings.TrimSpace(values["public_key_base64"])
	mainAPI := strings.TrimSpace(values["main_api_endpoint"])
	if keyID == "" || len(keyID) > 64 || keyBase64 == "" || mainAPI == "" {
		return nil, errors.New("主站配置未完成")
	}
	if err := ValidateAPIEndpoint(mainAPI); err != nil {
		return nil, err
	}
	parsed, err := url.Parse(mainAPI)
	if err != nil || strings.HasSuffix(strings.TrimRight(parsed.Path, "/"), ReadReportPath) {
		return nil, errors.New("主站API基础地址无效")
	}
	if len(keyBase64) > 11000 {
		return nil, errors.New("主站签名公钥格式无效")
	}
	blockBytes, err := base64.StdEncoding.DecodeString(keyBase64)
	if err != nil {
		return nil, errors.New("无法读取主站签名公钥")
	}
	public, err := ParsePublicKey(blockBytes)
	if err != nil {
		return nil, err
	}
	return &MainStationConfig{KeyID: keyID, PublicKey: public, MainAPIEndpoint: strings.TrimRight(mainAPI, "/")}, nil
}

func LoadConfig() (*Config, error) {
	station, err := LoadMainStationConfig()
	if err != nil {
		return nil, err
	}
	receivePath := strings.TrimSpace(viper.GetString("update_notification.receive_path"))
	if receivePath == "" {
		receivePath = ReceivePath
	}
	if err := ValidateReceivePath(receivePath); err != nil {
		return nil, err
	}
	return &Config{MainStationConfig: *station, ReceivePath: receivePath}, nil
}

func ValidateReceivePath(receivePath string) error {
	if !strings.HasPrefix(receivePath, "/") || !strings.HasSuffix(receivePath, ReceivePath) || strings.ContainsAny(receivePath, "%?#") || strings.Contains(receivePath, "//") || path.Clean(receivePath) != receivePath {
		return errors.New("客户通知外部签名路径无效")
	}
	return nil
}

func ParsePublicKey(data []byte) (*rsa.PublicKey, error) {
	if len(data) > 8192 {
		return nil, errors.New("主站签名公钥格式无效")
	}
	block, rest := pem.Decode(data)
	if block == nil || block.Type != "PUBLIC KEY" || len(strings.TrimSpace(string(rest))) != 0 {
		return nil, errors.New("主站签名公钥格式无效")
	}
	parsedKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, errors.New("主站签名公钥格式无效")
	}
	public, ok := parsedKey.(*rsa.PublicKey)
	if !ok || public.Size() < 256 {
		return nil, errors.New("主站签名公钥必须为至少2048位RSA密钥")
	}
	return public, nil
}
