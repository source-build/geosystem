package models

import (
	"time"

	"github.com/source-build/go-fit"
	"sourcebuild.cn/code/microservices/geo/consts/bizstatus"
	"sourcebuild.cn/code/microservices/geo/internal/knowledgemodules"
)

// CreationKnowledgeSnapshot 保存创作开始时选定的知识库素材，不依赖之后的知识库编辑。
type CreationKnowledgeSnapshot struct {
	Modules            []knowledgemodules.Module `json:"modules"`                // 按请求顺序保存的模块。
	CompanyName        string                    `json:"company_name,omitempty"` // 仅在选择品牌介绍模块时保存的公司全称。
	BrandName          string                    `json:"brand_name,omitempty"`   // 仅在选择品牌介绍模块时保存的品牌简称。
	CreationDirections []string                  `json:"creation_directions"`    // 本次确认的创作方向。
	CopywritingTypes   []string                  `json:"copywriting_types"`      // 本次确认的文案类型。
}

// CreationTask 创作任务
type CreationTask struct {
	fit.Model
	TenantID string `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id"`
	UserID   uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;comment:用户id"`
	Name     string `json:"name,omitempty" gorm:"type:varchar(100);comment:任务名称"`

	// ============= 素材选择（文本快照 + 可选ref） =============
	BrandName         string  `json:"brand_name,omitempty" gorm:"type:varchar(100);comment:品牌简称"`
	CompanyName       string  `json:"company_name,omitempty" gorm:"type:varchar(100);comment:公司全称"`
	BrandKeywords     string  `json:"brand_keywords,omitempty" gorm:"type:varchar(100);comment:品牌命中词"`
	KeywordText       string  `json:"keyword_text,omitempty" gorm:"type:varchar(100);comment:主关键词"`
	KeywordRefID      uint    `json:"keyword_ref_id,omitempty" gorm:"type:bigint;comment:关键词引用id"`
	KbID              uint    `json:"kb_id,omitempty" gorm:"type:bigint;comment:知识库id"`
	TopicIds          string  `json:"topic_ids,omitempty" gorm:"type:jsonb;comment:选题ids(json字符串)"`
	KnowledgeSnapshot *string `json:"-" gorm:"type:jsonb;comment:所选知识库模块及允许使用的品牌基础信息快照"`

	ImageID    uint `json:"image_id,omitempty" gorm:"type:bigint;comment:图库id"`
	ImageCount int  `json:"image_count,omitempty" gorm:"type:smallint;default:0;comment:文章配图数量"`
	TemplateID uint `json:"template_id,omitempty" gorm:"type:bigint;comment:文章创作模版id(指令) 0=随机生成文章"`
	TitleID    uint `json:"title_id,omitempty" gorm:"type:bigint;comment:标题创作模版id(指令) 0=不重写标题(使用关键词下的选题)"`

	ArticleClassID uint `json:"article_class_id,omitempty" gorm:"type:bigint;comment:文章分类id"`
	ArticleCount   int  `json:"article_count,omitempty" gorm:"type:smallint;default:1;comment:创作数量"`
	CreatedCount   int  `json:"created_count,omitempty" gorm:"type:smallint;default:0;comment:已创作数量"`

	TaskPower        float64 `json:"task_power,omitempty" gorm:"type:decimal(10,2);not null;default:0;comment:任务算力"`
	PerArticlePower  float64 `json:"per_article_power,omitempty" gorm:"type:decimal(10,2);not null;default:0;comment:每篇文章算力"`
	ConsumptionPower float64 `json:"consumption_power,omitempty" gorm:"type:decimal(10,2);not null;default:0;comment:消耗算力"`

	TotalUseToken int `json:"total_use_token,omitempty" gorm:"type:integer;not null;default:0;comment:总token消耗"`

	StartTime *time.Time `json:"start_time,omitempty" gorm:"type:timestamptz;default:null;comment:开始处理时间"`
	EndTime   *time.Time `json:"end_time,omitempty" gorm:"type:timestamptz;default:null;comment:结束时间，成功/失败"`
	Remark    string     `json:"remark,omitempty" gorm:"type:text;comment:备注"`

	Status bizstatus.CreationTaskStatus `json:"status,omitempty" gorm:"type:smallint;default:1;comment:状态 1:已创建,待处理 2:任务处理中 3:创作成功 4:创作失败"`

	ArticleClassName string `json:"article_class_name,omitempty" gorm:"->"`
}

func (CreationTask) TableName() string {
	return "sourcebuild-geo-creation-task"
}
