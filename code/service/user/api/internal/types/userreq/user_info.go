package userreq

type UpdateUserInfoRequest struct {
	Nickname string `json:"nickname" validate:"max=20"`
	Avatar   string `json:"avatar" validate:"max=128"`
}

type UploadUserAvatarByUrlRequest struct {
	RemoteUrl string `json:"remote_url" validate:"max=500"`
}

type DeleteUserJwtRequest struct {
	Jwt string `json:"jwt" form:"jwt" validate:"required"`
}
