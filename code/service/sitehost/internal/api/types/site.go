package types

import "fmt"

type PublishedBuild struct {
	ProjectID      uint   `gorm:"column:project_id"`
	CreatorUserID  uint   `gorm:"column:creator_user_id"`
	TenantID       string `gorm:"column:tenant_id"`
	BuildID        uint   `gorm:"column:build_id"`
	ArtifactPrefix string `gorm:"column:artifact_prefix"`
	RevisionID     uint   `gorm:"column:revision_id"`
	DynamicData    string `gorm:"column:dynamic_data"`
	SiteSpec       string `gorm:"column:site_spec"`
	SiteSettings   string `gorm:"column:site_settings"`
}

type PublicationRequest struct {
	ProjectID uint
	RootID    uint
	CitySlug  string
	IsCity    bool
}

type Publication struct {
	Build    PublishedBuild
	RootID   uint
	CitySlug string
}

type Document struct {
	Body           []byte
	ContentType    string
	CSP            string
	ReferrerPolicy string
	Redirect       string
}

type Pagination struct {
	Page     int64
	Provided bool
	Valid    bool
}

type ErrorKind uint8

const (
	ErrorNotFound ErrorKind = iota + 1
	ErrorInvalidRequest
	ErrorUnavailable
	ErrorBadGateway
)

type PublicError struct {
	Kind    ErrorKind
	Message string
	Cause   error
}

func (e *PublicError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *PublicError) Unwrap() error { return e.Cause }

func NotFound() error { return &PublicError{Kind: ErrorNotFound, Message: "404 page not found"} }
func Unavailable(err error) error {
	return &PublicError{Kind: ErrorUnavailable, Message: "service unavailable", Cause: err}
}
func BadGateway(err error) error {
	return &PublicError{Kind: ErrorBadGateway, Message: "bad gateway", Cause: err}
}
