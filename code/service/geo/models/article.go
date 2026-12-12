package models

import "github.com/source-build/go-fit"

type Article struct {
	fit.Model
	TenantID             string `json:"tenant_id,omitempty" gorm:"type:varchar(6);comment:租户id"`
	UserID               uint   `json:"user_id,omitempty" gorm:"type:bigint;not null;comment:用户id"`
	TaskID               uint   `json:"task_id,omitempty" gorm:"type:bigint;not null;comment:创作任务id"`
	Title                string `json:"title,omitempty" gorm:"type:varchar(255);not null;comment:文章标题"`
	OriginalTitle        string `json:"original_title,omitempty" gorm:"type:varchar(255);comment:原始标题(润色前)"`
	TopicID              uint   `json:"topic_id,omitempty" gorm:"type:bigint;comment:选题id(用于后续更新收录状态，id对应的选题可能为空)"`
	Content              string `json:"content,omitempty" gorm:"type:text;comment:文章正文"`
	Tokens               int    `json:"tokens,omitempty" gorm:"type:integer;default:0;comment:token消耗"`
	ArticleClassID       uint   `json:"article_class_id,omitempty" gorm:"type:bigint;comment:文章分类id"`
	KeywordText          string `json:"keyword_text,omitempty" gorm:"type:varchar(100);comment:主关键词"`
	KeywordRefID         uint   `json:"keyword_ref_id,omitempty" gorm:"type:bigint;comment:关键词引用id"`
	BrandKeywords        string `json:"brand_keywords,omitempty" gorm:"type:varchar(100);comment:品牌命中词(从知识库中获取)"`
	KbID                 uint   `json:"kb_id,omitempty" gorm:"type:bigint;comment:知识库id"`
	TitleRewritten       bool   `json:"title_rewritten,omitempty" gorm:"default:false;comment:是否重写标题"`
	Source               int    `json:"source,omitempty" gorm:"type:smallint;default:0;comment:来源 0:AI创作 1:手动创作"`
	ImageoverURLs        string `json:"imageover_urls,omitempty" gorm:"type:json;comment:文章配图url列表"`
	TotalSubmissionCount int    `json:"total_submission_count,omitempty" gorm:"type:integer;default:0;comment:累计投稿次数"`

	ArticleClassName string `json:"article_class_name,omitempty" gorm:"->"`
	TaskName         string `json:"task_name,omitempty" gorm:"->"`
}

func (Article) TableName() string {
	return "sourcebuild-geo-article"
}
