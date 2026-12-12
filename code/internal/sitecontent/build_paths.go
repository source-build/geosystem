package sitecontent

import (
	"encoding/hex"
	"fmt"
	"strings"
)

func BuildObjectPrefix(userID, projectID, buildID uint, committedPrefix string) (string, error) {
	if userID == 0 || projectID == 0 || buildID == 0 {
		return "", fmt.Errorf("构建产物归属无效")
	}
	legacy := fmt.Sprintf("cloud/%d/site/%d/builds/%d/", userID, projectID, buildID)
	if committedPrefix == "" || committedPrefix == legacy {
		return legacy, nil
	}
	runs := legacy + "runs/"
	if !strings.HasPrefix(committedPrefix, runs) || !strings.HasSuffix(committedPrefix, "/") {
		return "", fmt.Errorf("构建产物前缀无效")
	}
	token := strings.TrimSuffix(strings.TrimPrefix(committedPrefix, runs), "/")
	if len(token) != 32 {
		return "", fmt.Errorf("构建执行代次无效")
	}
	if _, err := hex.DecodeString(token); err != nil {
		return "", fmt.Errorf("构建执行代次无效")
	}
	return committedPrefix, nil
}
