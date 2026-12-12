package types

import "time"

type DesktopReleaseTargets struct {
	Platform    string   `json:"platform" form:"platform" binding:"required"`
	Arch        string   `json:"arch" form:"arch" binding:"required"`
	CustomerIDs []string `json:"customer_ids" form:"customer_ids" binding:"required,min=1,max=200,dive,required,max=64"`
}

type DesktopReleaseRequest struct {
	DesktopReleaseTargets
	UploadID    string    `json:"upload_id" binding:"required,len=22"`
	EffectiveAt time.Time `json:"effective_at" form:"effective_at" binding:"required"`
}

type DesktopUploadRequest struct {
	DesktopReleaseTargets
	InstallerSize int64 `json:"installer_size" binding:"required"`
	BlockmapSize  int64 `json:"blockmap_size" binding:"required"`
	ManifestSize  int64 `json:"manifest_size" binding:"required"`
}

type DesktopDeviceRequest struct {
	CustomerID string `json:"customer_id" binding:"required,max=64"`
	Name       string `json:"name" binding:"required,max=128"`
	Platform   string `json:"platform" binding:"required"`
	Arch       string `json:"arch" binding:"required"`
}

type DesktopPollRequest struct {
	Platform string `json:"platform" binding:"required"`
	Arch     string `json:"arch" binding:"required"`
	Version  string `json:"version" binding:"required"`
}

type DesktopReportRequest struct {
	ReleaseID string `json:"release_id" binding:"required,uuid"`
	State     string `json:"state" binding:"required,oneof=waiting_idle downloading installing failed"`
	Reason    string `json:"reason" binding:"omitempty,oneof=manifest download install restart"`
}

type DesktopPageRequest struct {
	Page       int    `form:"page" binding:"required,min=1,max=1000000"`
	PageSize   int    `form:"page_size" binding:"required,min=1,max=100"`
	CustomerID string `form:"customer_id" binding:"omitempty,max=64"`
}
