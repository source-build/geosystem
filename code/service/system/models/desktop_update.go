package models

import "time"

type DesktopUpdateRelease struct {
	ID            string    `json:"id"`
	Platform      string    `json:"platform"`
	Arch          string    `json:"arch"`
	Version       string    `json:"version"`
	EffectiveAt   time.Time `json:"effective_at"`
	CreatedAt     time.Time `json:"created_at"`
	Installer     string    `json:"installer"`
	InstallerSize int64     `json:"installer_size"`
	SHA512        string    `json:"-" gorm:"column:sha512"`
}

func (DesktopUpdateRelease) TableName() string { return "desktop_update_release" }

type DesktopUpdateTarget struct {
	ReleaseID  string
	CustomerID string
}

func (DesktopUpdateTarget) TableName() string { return "desktop_update_target" }

type DesktopUpdateDevice struct {
	ID             string     `json:"id"`
	CustomerID     string     `json:"customer_id"`
	Name           string     `json:"name"`
	Platform       string     `json:"platform"`
	Arch           string     `json:"arch"`
	TokenHash      []byte     `json:"-"`
	CurrentVersion string     `json:"current_version"`
	LastSeenAt     *time.Time `json:"last_seen_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

func (DesktopUpdateDevice) TableName() string { return "desktop_update_device" }
