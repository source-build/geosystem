package captchareq

const (
	PurposeTenantLogin = "tenant_login"
	PurposeAdminLogin  = "admin_login"
)

type InitRequest struct {
	Purpose     string `json:"purpose" validate:"required,oneof=tenant_login admin_login"`
	CanvasWidth int    `json:"canvas_width" validate:"omitempty,min=200,max=1000"`
}

type TracePoint [3]int

type VerifyRequest struct {
	Purpose     string       `json:"purpose" validate:"required,oneof=tenant_login admin_login"`
	ChallengeID string       `json:"challenge_id" validate:"required,min=16,max=128"`
	OffsetX     int          `json:"offset_x" validate:"min=0,max=1000"`
	Trace       []TracePoint `json:"trace" validate:"max=120"`
}

func PurposeIsLoginCaptcha(purpose string) bool {
	return purpose == "tenant_login" || purpose == "admin_login"
}
