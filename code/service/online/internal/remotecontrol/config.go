package remotecontrol

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"net/url"
	"strconv"
	"time"

	"github.com/spf13/viper"
)

type ICEServer struct {
	URLs       []string `json:"urls" mapstructure:"urls"`
	Username   string   `json:"username,omitempty" mapstructure:"username"`
	Credential string   `json:"credential,omitempty" mapstructure:"credential"`
}

func AllowedOrigin(origin string) bool {
	if len(origin) == 0 || len(origin) > 2048 {
		return false
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed == nil || parsed.Host == "" || parsed.User != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Path != "" {
		return false
	}
	return true
}

func matchesOrigin(registered, presented string) bool {
	return AllowedOrigin(presented) && registered == presented
}

func iceServers(expires int64, id string) ([]ICEServer, error) {
	servers := []ICEServer{}
	if err := viper.UnmarshalKey("remote.ice_servers", &servers); err != nil {
		return nil, denied("远控ICE配置无效")
	}
	if len(servers) > 8 {
		return nil, denied("远控ICE配置过多")
	}
	secret := viper.GetString("remote.turn_secret")
	for i := range servers {
		if len(servers[i].URLs) == 0 || len(servers[i].URLs) > 8 {
			return nil, denied("远控ICE地址无效")
		}
		turn := false
		for _, address := range servers[i].URLs {
			if len(address) > 2048 {
				return nil, denied("远控ICE地址过长")
			}
			u, err := url.Parse(address)
			if err != nil || (u.Scheme != "stun" && u.Scheme != "stuns" && u.Scheme != "turn" && u.Scheme != "turns") {
				return nil, denied("远控ICE协议无效")
			}
			if u.Scheme == "turn" || u.Scheme == "turns" {
				turn = true
			}
		}
		if turn && secret != "" {
			username := strconv.FormatInt(expires/1000+60, 10) + ":" + id
			mac := hmac.New(sha1.New, []byte(secret))
			_, _ = mac.Write([]byte(username))
			servers[i].Username = username
			servers[i].Credential = base64.StdEncoding.EncodeToString(mac.Sum(nil))
		}
		if turn && (servers[i].Username == "" || servers[i].Credential == "") {
			return nil, denied("远控TURN凭据未配置")
		}
	}
	return servers, nil
}

func sessionDuration() time.Duration {
	seconds := viper.GetInt("remote.session_seconds")
	if seconds <= 0 || seconds > 600 {
		seconds = 600
	}
	return time.Duration(seconds) * time.Second
}
