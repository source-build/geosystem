package uuidutil

import (
	"encoding/base64"

	"github.com/google/uuid"
)

func GenerateUUID() string {
	return uuid.New().String()
}

func GenerateShort32() string {
	uid := uuid.New().String()
	return uid[:8] + uid[9:13] + uid[14:18] + uid[19:23] + uid[24:]
}

func GenerateShort22() string {
	uid := uuid.New()
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(uid[:])
}

func GenerateShort26() string {
	uid := uuid.New()
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(uid[:])
}

func FromShort32(short32 string) (string, bool) {
	if len(short32) != 32 {
		return "", false
	}
	return short32[:8] + "-" + short32[8:12] + "-" + short32[12:16] + "-" + short32[16:20] + "-" + short32[20:], true
}
