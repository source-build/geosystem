package rediskeys

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func UpdateNotificationNonceKey(customerID, keyID, nonce string) string {
	identity := sha256.Sum256([]byte(customerID + "\x00" + keyID))
	return strings.Join([]string{Namespace, "SYSTEM", "UPDATE_NOTIFICATION", "NONCE", hex.EncodeToString(identity[:]), nonce}, ":")
}

func NotificationAssistTaskKey(taskID string) string {
	return strings.Join([]string{Namespace, "SYSTEM", "NOTIFICATION_ASSIST", "TASK", taskID}, ":")
}
