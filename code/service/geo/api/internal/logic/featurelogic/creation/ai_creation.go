package creation

import (
	"context"
	"encoding/json"
	"fmt"
	"sourcebuild.cn/code/microservices/internal/accountscope"
	"sourcebuild.cn/code/microservices/internal/dbtable"
	"strconv"
	"strings"
	"time"

	"github.com/avast/retry-go/v4"
	"github.com/shopspring/decimal"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/source-build/go-fit/frpc"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/geo/api/internal/svc"
	modulereq "sourcebuild.cn/code/microservices/geo/api/internal/types/featurereq/creation"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	"sourcebuild.cn/code/microservices/geo/internal/knowledgemodules"
	"sourcebuild.cn/code/microservices/geo/models"
	"sourcebuild.cn/code/microservices/internal/mq/queues"
	"sourcebuild.cn/code/microservices/internal/pb/userpb"
	"sourcebuild.cn/code/microservices/internal/scopes"
	"sourcebuild.cn/code/microservices/internal/utils/sqlutil"
)

type AICreationLogic struct {
	PG       *gorm.DB
	Svc      *svc.ServiceContext
	Ctx      context.Context
	TenantId string
	UserId   uint
}

// CreateAICreationTask AI创作任务
func (l *AICreationLogic) CreateAICreationTask(req modulereq.CreateAICreationTaskRequest) (any, error) {
	const (
		basePriceKey       = "ai_creation_base_price"
		perArticlePriceKey = "ai_creation_per_article_price"
		bizType            = "ai_creation_task"
	)

	// 在任何计费 RPC 前确认知识库归属并固定本次选用的文本素材。
	var knowledgeBase models.KnowledgeBase
	knowledgeBaseCount, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Select("id,brand_name,brand_keywords,company_name,modules,creation_directions,copywriting_types").Where("id = ? AND user_id = ?", req.KnowledgeBaseID, l.UserId).First(&knowledgeBase))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "查询知识库失败", err)
	}
	if knowledgeBaseCount.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "知识库不存在")
	}
	if len(req.KnowledgeModuleIDs) == 0 || len(req.KnowledgeModuleIDs) > knowledgemodules.MaxModules {
		return fres.ClientErrResp(fres.StatusClientErr, "请选择有效的知识库模块")
	}
	modules, err := knowledgemodules.Decode(knowledgeBase.Modules)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "读取知识库模块失败", err)
	}
	byID := make(map[string]knowledgemodules.Module, len(modules))
	for _, module := range modules {
		byID[module.ID] = module
	}
	snapshot := models.CreationKnowledgeSnapshot{
		Modules:            make([]knowledgemodules.Module, 0, len(req.KnowledgeModuleIDs)),
		CreationDirections: knowledgemodules.EffectiveWritingOptions(req.CreationDirections, knowledgeBase.CreationDirections),
		CopywritingTypes:   knowledgemodules.EffectiveWritingOptions(req.CopywritingTypes, knowledgeBase.CopywritingTypes),
	}
	for _, id := range req.KnowledgeModuleIDs {
		module, ok := byID[id]
		if strings.TrimSpace(id) == "" || !ok || strings.TrimSpace(module.Content) == "" {
			return fres.ClientErrResp(fres.StatusClientErr, "所选模块重复、不属于该知识库或没有正文，请重新选择")
		}
		delete(byID, id) // 每个模块仅能选择一次。
		snapshot.Modules = append(snapshot.Modules, module)
		if module.Type == "brand" {
			snapshot.CompanyName = knowledgeBase.CompanyName
			snapshot.BrandName = knowledgeBase.BrandName
		}
	}
	snapshotJSON, err := json.Marshal(snapshot)
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, "保存知识库素材快照失败", err)
	}
	knowledgeSnapshot := string(snapshotJSON)

	var keyword models.Keyword
	keywordTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Select("id,main_keyword").Where("id = ? AND user_id = ?", req.KeywordID, l.UserId).First(&keyword))
	if err != nil {
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}
	if keywordTx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "关键词不存在")
	}

	var articleClass models.ArticleClass
	if req.ArticleClassID > 0 {
		articleClassTx, err := fit.HandleGormQueryErrorFromTx(l.PG.Scopes(scopes.WithTenant(l.TenantId)).Select("id,name").Where("id = ? AND user_id = ?", req.ArticleClassID, l.UserId).First(&articleClass))
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		if articleClassTx.RowsAffected == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "所选分类不存在")
		}
	}

	if req.ContentInstruction > 0 {
		contentInstructionCount, err := sqlutil.Count(l.PG.Model(&models.CreationTemplate{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ? AND type = 0 AND id = ?", l.UserId, req.ContentInstruction), 1)
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		if contentInstructionCount == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "内容创作指令不存在")
		}
	}

	if req.TitleInstruction > 0 {
		titleInstructionCount, err := sqlutil.Count(l.PG.Model(&models.CreationTemplate{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ? AND type = 1 AND id = ?", l.UserId, req.TitleInstruction), 1)
		if err != nil {
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		if titleInstructionCount == 0 {
			return fres.ClientErrResp(fres.StatusClientErr, "标题创作指令不存在")
		}
	}

	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[rpc] connect user service failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
	}
	defer conn.Close()

	pricingClient := userpb.NewTenantPricingClient(conn)
	batchResp, err := pricingClient.GetTenantPricingBatch(l.Ctx, &userpb.GetTenantPricingBatchRequest{
		TenantId: l.TenantId,
		Keys:     []string{basePriceKey, perArticlePriceKey},
	})
	if err != nil {
		flog.Error("[rpc] get ai creation pricing batch failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	taskPower := batchResp.Values[basePriceKey]
	perArticlePower := batchResp.Values[perArticlePriceKey]

	amountDecimal := decimal.NewFromFloat(taskPower).Add(decimal.NewFromFloat(perArticlePower).Mul(decimal.NewFromInt(int64(req.Count - 1))))
	if amountDecimal.IsNegative() {
		amountDecimal = decimal.Zero
	}

	amount := amountDecimal.InexactFloat64()

	accountClient := userpb.NewUserAccountClient(conn)

	if amount > 0 {
		checkResp, err := accountClient.CheckBalance(accountscope.FeatureBalance(l.Ctx), &userpb.CheckBalanceRequest{
			UserId: uint64(l.UserId),
			Amount: amount,
		})
		if err != nil {
			flog.Error("[rpc] check balance failed", zap.Error(err))
			return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
		}
		if !checkResp.Sufficient {
			return fres.ClientErrResp(fres.StatusClientErr, "可用算力不足")
		}
	}

	var task models.CreationTask
	preDeducted := false
	err = l.PG.Transaction(func(tx *gorm.DB) error {
		task = models.CreationTask{
			BrandName:         knowledgeBase.BrandName,
			CompanyName:       knowledgeBase.CompanyName,
			BrandKeywords:     knowledgeBase.BrandKeywords, // 品牌命中词
			KeywordText:       keyword.MainKeyword,
			KeywordRefID:      keyword.ID,
			TopicIds:          func() string { b, _ := json.Marshal(req.TopicsIds); return string(b) }(),
			TenantID:          l.TenantId,
			UserID:            l.UserId,
			Name:              req.Name,
			KbID:              req.KnowledgeBaseID,
			KnowledgeSnapshot: &knowledgeSnapshot,
			TemplateID:        uint(req.ContentInstruction), // 内容创作指令 → 文章创作模版id
			TitleID:           uint(req.TitleInstruction),   // 标题创作指令 → 标题创作模版id
			ArticleCount:      req.Count,
			TaskPower:         taskPower,
			PerArticlePower:   perArticlePower,
			ConsumptionPower:  amount,
			Status:            bizstatus.CreationTaskStatusCreated,
		}
		if req.ImageLibraryID > 0 {
			task.ImageID = req.ImageLibraryID
			task.ImageCount = req.Count
		}

		if req.ArticleClassID > 0 {
			task.ArticleClassID = articleClass.ID
		} else {
			newArticleClass := models.ArticleClass{
				TenantID:       l.TenantId,
				UserID:         l.UserId,
				Name:           req.Name,
				ArticleCount:   0,
				RemainingCount: -1,
			}
			err = tx.Create(&newArticleClass).Error
			if err != nil {
				flog.Error("create article_class failed", zap.Error(err))
				return err
			}

			task.ArticleClassID = newArticleClass.ID
		}

		if err = tx.Create(&task).Error; err != nil {
			flog.Error("[pg] create creation_task failed", zap.Error(err))
			return err
		}

		if err = tx.Model(&models.KnowledgeBase{}).Where("id = ?", req.KnowledgeBaseID).Update("referenced_task_count", gorm.Expr("referenced_task_count + 1")).Error; err != nil {
			flog.Error("[pg] update "+dbtable.Postgres(models.KnowledgeBase{}.TableName())+" referenced_task_count failed", zap.Error(err))
			return err
		}

		if amount > 0 {
			deductResp, err := accountClient.PreDeduct(l.Ctx, &userpb.PreDeductRequest{
				UserId:  uint64(l.UserId),
				Amount:  amount,
				Subject: fmt.Sprintf("AI创作任务-%s", req.Name),
				BizType: bizType,
				BizId:   strconv.Itoa(int(task.ID)),
			})
			if err != nil {
				flog.Error("[rpc] pre deduct failed", zap.Error(err))
				return err
			}
			if deductResp.Code != fres.StatusOK {
				return fmt.Errorf("预扣款失败 code=%d", deductResp.Code)
			}
			preDeducted = true
		}

		return nil
	})
	if err != nil {
		if preDeducted {
			if _, compErr := accountClient.ReturnPreDeduct(l.Ctx, &userpb.PreDeductRequest{
				UserId:  uint64(l.UserId),
				Amount:  amount,
				Subject: fmt.Sprintf("AI创作任务失败退回-%s", req.Name),
				BizType: bizType,
				BizId:   strconv.Itoa(int(task.ID)),
			}); compErr != nil {
				flog.Error("[rpc] compensate return pre deduct failed, need manual fix",
					zap.Uint("user_id", l.UserId),
					zap.Float64("amount", amount),
					zap.Error(compErr))
			}
		}
		return fres.InternalErrResp(fres.StatusInternalErr, "创建任务失败")
	}

	publishErr := retry.Do(func() error {
		q, err := queues.NewAICreationQueue()
		if err != nil {
			return err
		}
		defer q.Close()
		return q.Publish(fit.H{"task_id": task.ID})
	}, retry.Attempts(10), retry.Delay(500*time.Millisecond))
	if publishErr != nil {
		flog.Error("[mq] publish ai creation task failed after retries, compensate", zap.Uint("task_id", task.ID), zap.Error(publishErr))

		if delErr := l.PG.Unscoped().Delete(&models.CreationTask{}, task.ID).Error; delErr != nil {
			flog.Error("[pg] compensate delete creation_task failed, need manual fix", zap.Uint("task_id", task.ID), zap.Error(delErr))
		}

		if kbErr := l.PG.Model(&models.KnowledgeBase{}).Where("id = ?", req.KnowledgeBaseID).Update("referenced_task_count", gorm.Expr("referenced_task_count - 1")).Error; kbErr != nil {
			flog.Error("[pg] compensate decrement knowledge_base referenced_task_count failed, need manual fix", zap.Uint("knowledge_base_id", req.KnowledgeBaseID), zap.Error(kbErr))
		}

		if amount > 0 {
			if _, retErr := accountClient.ReturnPreDeduct(l.Ctx, &userpb.PreDeductRequest{
				UserId:  uint64(l.UserId),
				Amount:  amount,
				Subject: fmt.Sprintf("AI创作任务投递失败退回-%s", req.Name),
				BizType: bizType,
				BizId:   strconv.Itoa(int(task.ID)),
			}); retErr != nil {
				flog.Error("[rpc] compensate return pre deduct failed, need manual fix", zap.Uint("task_id", task.ID), zap.Float64("amount", amount), zap.Error(retErr))
			}
		}

		return fres.InternalErrResp(fres.StatusInternalErr, "任务投递失败，已自动退回")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "创建成功",
		Result: fit.H{"id": task.ID, "amount": amount},
	}, nil
}

// CreationTaskList 查询AI创作任务列表
func (l *AICreationLogic) CreationTaskList(req modulereq.QueryCreationTaskListRequest) (any, error) {
	buildQuery := func() *gorm.DB {
		q := l.PG.Model(&models.CreationTask{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ?", l.UserId)
		if req.Name != "" {
			q = q.Where("name ILIKE ?", "%"+req.Name+"%")
		}
		if req.Status != nil {
			q = q.Where("status = ?", *req.Status)
		}
		if req.StartTime != "" {
			q = q.Where("created_at >= ?", req.StartTime+" 00:00:00")
		}
		if req.EndTime != "" {
			q = q.Where("created_at <= ?", req.EndTime+" 23:59:59")
		}
		return q
	}

	var total int64
	if err := fit.HandleGormQueryError(buildQuery().Count(&total).Error); err != nil {
		flog.Error("count creation_task failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	var rows []struct {
		models.CreationTask          // 创作任务列表原有字段；不对外暴露素材快照。
		KnowledgeModuleIDs  []string `json:"knowledge_module_ids" gorm:"column:knowledge_module_ids;->;serializer:json"` // 重试时回填的模块 ID，旧任务为空数组。
		CreationDirections  []string `json:"creation_directions" gorm:"column:creation_directions;->;serializer:json"`   // 用于重试，nil 表示历史任务无偏好快照。
		CopywritingTypes    []string `json:"copywriting_types" gorm:"column:copywriting_types;->;serializer:json"`       // 用于重试，空数组表示主动清空。
	}
	// 只在数据库内投影有序的模块 ID，不读取快照正文或图片。
	if err := fit.HandleGormQueryError(buildQuery().Select(fmt.Sprintf(`
		id, created_at, updated_at, deleted_at, tenant_id, user_id, name,
		brand_name, company_name, brand_keywords, keyword_text, keyword_ref_id, kb_id, topic_ids,
		image_id, image_count, template_id, title_id, article_class_id, article_count, created_count,
		task_power, per_article_power, consumption_power, total_use_token, start_time, end_time, remark, status,
		(SELECT name FROM %s WHERE id = %s.article_class_id) AS article_class_name,
		COALESCE(jsonb_path_query_array(knowledge_snapshot, '$.modules[*].id'), '[]'::jsonb) AS knowledge_module_ids,
		knowledge_snapshot->'creation_directions' AS creation_directions,
		knowledge_snapshot->'copywriting_types' AS copywriting_types`, dbtable.Postgres(models.ArticleClass{}.TableName()), dbtable.Postgres(models.CreationTask{}.TableName()))).
		Order("id DESC").Offset(req.Offset()).Limit(req.PageSize).Find(&rows).Error); err != nil {
		flog.Error("query creation_task list failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"total": total,
			"rows":  rows,
		},
	}, nil
}

// CreationTaskOptions AI创作任务选项（前端选择器用，仅返回 id 和 label，不分页）
func (l *AICreationLogic) CreationTaskOptions() (any, error) {
	var options []map[string]interface{}
	if err := fit.HandleGormQueryError(l.PG.Model(&models.CreationTask{}).Scopes(scopes.WithTenant(l.TenantId)).Where("user_id = ?", l.UserId).Select("id, name AS label").Order("id DESC").Find(&options).Error); err != nil {
		flog.Error("query creation_task options failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	return fres.ResponseOK{
		Code:   fres.StatusOK,
		Msg:    "查询成功",
		Result: options,
	}, nil
}

// CreationPricing 查询AI创作定价（起始价 + 每篇价）
func (l *AICreationLogic) CreationPricing() (any, error) {
	conn, err := frpc.NewClient("user")
	if err != nil {
		flog.Error("[rpc] connect user service failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "用户服务离线")
	}
	defer conn.Close()

	resp, err := userpb.NewTenantPricingClient(conn).GetTenantPricingBatch(l.Ctx, &userpb.GetTenantPricingBatchRequest{
		TenantId: l.TenantId,
		Keys:     []string{"ai_creation_base_price", "ai_creation_per_article_price"},
	})
	if err != nil {
		flog.Error("[rpc] get ai creation pricing failed", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.ResponseOK{
		Code: fres.StatusOK,
		Msg:  "查询成功",
		Result: fit.H{
			"base_price":        resp.Values["ai_creation_base_price"],
			"per_article_price": resp.Values["ai_creation_per_article_price"],
		},
	}, nil
}
