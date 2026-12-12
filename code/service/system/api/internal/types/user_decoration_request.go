package types

type CreateDecorationUserBannerRequest struct {
	ClickType uint8  `json:"click_type" validate:"required,oneof=1 2"`
	OpenUrl   string `json:"open_url" validate:"max=512"`
	Url       string `json:"url" validate:"required,max=128"`
}

type UpdateDecorationUserBannerRequest struct {
	ID        uint   `json:"id" validate:"required"`
	ClickType uint8  `json:"click_type" validate:"required,oneof=1 2"`
	OpenUrl   string `json:"open_url" validate:"max=512"`
	Url       string `json:"url" validate:"required,max=128"`
}
