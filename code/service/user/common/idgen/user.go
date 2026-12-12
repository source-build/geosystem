package idgen

import (
	"fmt"

	"sourcebuild.cn/code/microservices/internal/gen"
)

func GenerateAdminUserPlatformID() string {
	return fmt.Sprintf("1%d", gen.NewID())
}

func GenerateUserPlatformID() string {
	return fmt.Sprintf("2%d", gen.NewID())
}

func GenerateTenantUserPlatformID() string {
	return fmt.Sprintf("3%d", gen.NewID())
}
