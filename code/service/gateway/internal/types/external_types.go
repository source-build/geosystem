package types

import (
	"github.com/source-build/go-fit"
)

type LoginRecord struct {
	fit.Model
	UserID      uint   `json:"user_id,omitempty"`
	Place       string `json:"place,omitempty" `
	Ip          string `json:"ip,omitempty"`
	DeviceId    uint   `json:"device_id,omitempty"`
	LoginMethod string `json:"login_method,omitempty"`
	DeviceType  string `json:"device_type,omitempty"`
}

type LoginDeviceManage struct {
	fit.Model
	UserID     uint   `json:"user_id,omitempty"`
	DeviceId   string `json:"device_id,omitempty"`
	DeviceName string `json:"device_name,omitempty"`
	LoginCount int    `json:"login_count,omitempty"`
}
