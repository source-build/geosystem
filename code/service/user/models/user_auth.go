package models

import (
	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/user/consts/biztype"
)

type UserAuth struct {
	fit.Model
	UserID       uint                     `json:"user_id"`
	User         User                     `json:"-" gorm:"foreignKey:UserID"`
	TenantId     string                   `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id(6位数)"`
	Identifier   string                   `json:"identifier,omitempty" gorm:"type:varchar(50);not null;comment:授权标识,如手机号/邮箱/openid"`
	Credential   string                   `json:"credential,omitempty" gorm:"type:varchar(512);comment:授权凭证,如密码/token"`
	IdentityType biztype.UserIdentityType `json:"identity_type,omitempty" gorm:"type:varchar(32);not null;comment:授权类型"`
	Subscription uint8                    `json:"subscription,omitempty" gorm:"type:tinyint;comment:是否已订阅 NULL:未知 1:订阅中 2:订阅已取消 如果是微信公众号,那就是用户是否关注了公众号"`
}

func (UserAuth) TableName() string {
	return "sourcebuild-geo-user-auth"
}
