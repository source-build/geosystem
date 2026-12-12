package specialdiagnosis

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
	logic "sourcebuild.cn/code/microservices/geo/api/internal/logic/featurelogic/specialdiagnosis"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	requests "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/specialdiagnosis"
	"sourcebuild.cn/code/microservices/internal/reqheader"
)

func invalidRequest(c *gin.Context, message string) {
	resp, err := fres.ClientErrResp(fres.StatusClientErr, message)
	fres.ResponseOtel(c, resp, err)
}

func requestLogic(c *gin.Context, svcCtx *svc.ServiceContext) *logic.Logic {
	tenant, tenantErr := reqheader.ExtractTenantId(c)
	user, userErr := reqheader.ExtractUserId(c)
	if tenantErr != nil || userErr != nil || user == 0 {
		invalidRequest(c, "请使用有租户归属的账号进行专项诊断")
		return nil
	}

	platform, _ := reqheader.ExtractPlatformId(c)
	ctx := c.Request.Context()
	return &logic.Logic{
		PG: svcCtx.PG.WithContext(ctx), Ctx: ctx, Svc: svcCtx,
		TenantID: tenant, UserID: user, PlatformID: platform,
	}
}

func PricingHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l := requestLogic(c, svcCtx)
		if l == nil {
			return
		}
		resp, err := l.Pricing()
		fres.ResponseOtel(c, resp, err)
	}
}

func CreateHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l := requestLogic(c, svcCtx)
		if l == nil {
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
		var input requests.CreateTaskRequest
		if err := c.ShouldBind(&input); err != nil {
			invalidRequest(c, "专项诊断参数无效")
			return
		}
		resp, err := l.Create(input)
		fres.ResponseOtel(c, resp, err)
	}
}

func ListHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l := requestLogic(c, svcCtx)
		if l == nil {
			return
		}
		before, err := strconv.ParseUint(c.DefaultQuery("before", "0"), 10, 63)
		if err != nil {
			invalidRequest(c, "分页参数无效")
			return
		}
		ownOnly, err := strconv.ParseBool(c.DefaultQuery("own_only", "false"))
		if err != nil {
			invalidRequest(c, "查看范围参数无效")
			return
		}

		var input requests.TaskListRequest
		input.Before, input.OwnOnly = before, ownOnly
		input.Search, input.Status, input.Platform = c.Query("search"), c.Query("status"), c.Query("platform")
		for _, filter := range []struct {
			name   string
			target *time.Time
		}{
			{"created_from", &input.CreatedFrom},
			{"created_before", &input.CreatedBefore},
		} {
			if value := c.Query(filter.name); value != "" {
				date, err := time.Parse(time.RFC3339, value)
				if err != nil {
					invalidRequest(c, "发起日期参数无效")
					return
				}
				*filter.target = date
			}
		}
		resp, err := l.List(input)
		fres.ResponseOtel(c, resp, err)
	}
}

func DetailHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l := requestLogic(c, svcCtx)
		if l == nil {
			return
		}
		taskID, ok := pathID(c, "id", "专项诊断任务 ID 无效")
		if !ok {
			return
		}
		if c.Query("include_token_usage") == "true" {
			page, err := strconv.Atoi(c.DefaultQuery("token_usage_page", "1"))
			if err != nil || page < 1 || page > 1000 {
				invalidRequest(c, "Token 明细分页参数无效")
				return
			}
			wordID, err := strconv.ParseUint(c.DefaultQuery("token_usage_word_id", "0"), 10, 63)
			if err != nil {
				invalidRequest(c, "关键词明细 ID 无效")
				return
			}
			resp, err := l.TokenUsage(taskID, wordID, page)
			fres.ResponseOtel(c, resp, err)
			return
		}
		resp, err := l.Detail(taskID, c.Query("include_metrics") == "true", c.Query("include_platforms") == "true")
		fres.ResponseOtel(c, resp, err)
	}
}

func WordHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l := requestLogic(c, svcCtx)
		if l == nil {
			return
		}
		taskID, ok := pathID(c, "id", "专项诊断任务 ID 无效")
		if !ok {
			return
		}
		wordID, ok := pathID(c, "word_id", "关键词明细 ID 无效")
		if !ok {
			return
		}
		resp, err := l.Word(taskID, wordID)
		fres.ResponseOtel(c, resp, err)
	}
}

func pathID(c *gin.Context, name, message string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 63)
	if err != nil || id == 0 {
		invalidRequest(c, message)
		return 0, false
	}
	return id, true
}

func KeywordsHandler(svcCtx *svc.ServiceContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		l := requestLogic(c, svcCtx)
		if l == nil {
			return
		}
		var input requests.KeywordListRequest
		if err := c.ShouldBind(&input); err != nil {
			invalidRequest(c, "关键词查询参数无效")
			return
		}
		if err := fit.Validate(input); err != nil {
			invalidRequest(c, err.Error())
			return
		}
		resp, err := l.Keywords(input)
		fres.ResponseOtel(c, resp, err)
	}
}
