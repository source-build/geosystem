package adminhandler

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	"sourcebuild.cn/code/microservices/geo/api/internal/logic/adminlogic"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	"sourcebuild.cn/code/microservices/geo/api/internal/types/adminreq"
)

func TestAIConfigHandler(_ *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req adminreq.TestAIConfigRequest
		if err := c.ShouldBind(&req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "AI 配置参数格式错误"})
			return
		}
		if err := fit.Validate(req); err != nil {
			fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: "请检查提供商、APIKey、BaseURL、Model 和 MaxTokens"})
			return
		}
		resp, err := (&adminlogic.AIConfigLogic{}).TestAIConfig(req)
		fres.ResponseOtel(c, resp, err)
	}
}
