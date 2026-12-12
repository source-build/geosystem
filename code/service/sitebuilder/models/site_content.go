package models

import (
	"time"

	"github.com/source-build/go-fit"
)

type SiteCarouselGroup struct {
	fit.Model
	ProjectID     uint   `json:"project_id" gorm:"type:bigint;not null;index;comment:站点项目ID"`
	TenantID      string `json:"tenant_id" gorm:"type:varchar(6);not null;index;comment:租户ID"`
	CreatorUserID uint   `json:"creator_user_id" gorm:"type:bigint;not null;index;comment:创建用户ID"`
	Name          string `json:"name" gorm:"type:varchar(100);not null;comment:轮播组名称"`
	SortOrder     int    `json:"sort_order" gorm:"type:integer;not null;default:0;comment:排序值"`
	Archived      bool   `json:"archived" gorm:"type:boolean;not null;default:false;comment:是否归档"`
}

func (SiteCarouselGroup) TableName() string { return "sourcebuild-geo-site-carousel-group" }

type SiteCarouselItem struct {
	fit.Model
	ProjectID        uint   `json:"project_id" gorm:"type:bigint;not null;index;comment:站点项目ID"`
	TenantID         string `json:"tenant_id" gorm:"type:varchar(6);not null;index;comment:租户ID"`
	CreatorUserID    uint   `json:"creator_user_id" gorm:"type:bigint;not null;index;comment:创建用户ID"`
	GroupID          uint   `json:"group_id" gorm:"type:bigint;not null;index;comment:轮播组ID"`
	Title            string `json:"title" gorm:"type:varchar(200);not null;default:'';comment:轮播标题"`
	MediaType        string `json:"media_type" gorm:"type:varchar(16);not null;default:'image';comment:素材类型 image图片 video视频"`
	VideoKey         string `json:"video_key" gorm:"type:varchar(512);not null;default:'';comment:原始授权云视频键"`
	VideoURL         string `json:"video_url" gorm:"type:varchar(1024);not null;default:'';comment:独立内容视频地址"`
	ImageKey         string `json:"image_key" gorm:"type:varchar(512);not null;default:'';comment:原始授权云图片键"`
	ImageURL         string `json:"image_url" gorm:"type:varchar(1024);not null;default:'';comment:独立内容图片地址"`
	LinkURL          string `json:"link_url" gorm:"type:varchar(1024);not null;default:'';comment:跳转地址"`
	SortOrder        int    `json:"sort_order" gorm:"type:integer;not null;default:0;comment:排序值"`
	Enabled          bool   `json:"enabled" gorm:"type:boolean;not null;default:false;comment:是否启用"`
	MediaState       string `json:"media_state" gorm:"type:varchar(32);not null;default:'idle';comment:素材状态(idle空闲/preparing准备中/cleanup_pending待补偿)"`
	MediaOperationID string `json:"-" gorm:"type:varchar(64);not null;default:'';comment:当前素材操作令牌"`
	MediaOperations  string `json:"-" gorm:"type:jsonb;not null;default:'[]';comment:当前素材操作及补偿记录"`
}

func (SiteCarouselItem) TableName() string { return "sourcebuild-geo-site-carousel-item" }

type SiteArticleCategory struct {
	fit.Model
	ProjectID     uint   `json:"project_id" gorm:"type:bigint;not null;index;comment:站点项目ID"`
	TenantID      string `json:"tenant_id" gorm:"type:varchar(6);not null;index;comment:租户ID"`
	CreatorUserID uint   `json:"creator_user_id" gorm:"type:bigint;not null;index;comment:创建用户ID"`
	Name          string `json:"name" gorm:"type:varchar(100);not null;comment:分类名称"`
	SortOrder     int    `json:"sort_order" gorm:"type:integer;not null;default:0;comment:排序值"`
	Archived      bool   `json:"archived" gorm:"type:boolean;not null;default:false;comment:是否归档"`
}

func (SiteArticleCategory) TableName() string { return "sourcebuild-geo-site-article-category" }

type SiteArticle struct {
	fit.Model
	ProjectID         uint       `json:"project_id" gorm:"type:bigint;not null;index;comment:站点项目ID"`
	TenantID          string     `json:"tenant_id" gorm:"type:varchar(6);not null;index;comment:租户ID"`
	CreatorUserID     uint       `json:"creator_user_id" gorm:"type:bigint;not null;index;comment:创建用户ID"`
	CategoryID        uint       `json:"category_id" gorm:"type:bigint;not null;index;comment:草稿分类ID"`
	Title             string     `json:"title" gorm:"type:varchar(200);not null;comment:草稿标题"`
	Summary           string     `json:"summary" gorm:"type:varchar(1000);not null;default:'';comment:草稿摘要"`
	CoverKey          string     `json:"cover_key" gorm:"type:varchar(512);not null;default:'';comment:草稿封面云图片键"`
	Markdown          string     `json:"markdown" gorm:"type:text;not null;default:'';comment:Markdown草稿正文"`
	SeoTitle          string     `json:"seo_title" gorm:"type:varchar(200);not null;default:'';comment:草稿SEO标题"`
	SeoDescription    string     `json:"seo_description" gorm:"type:varchar(1000);not null;default:'';comment:草稿SEO描述"`
	Status            string     `json:"status" gorm:"type:varchar(16);not null;default:'draft';index;comment:文章状态(draft未发布/published已发布/offline已下架)"`
	PublishedSnapshot string     `json:"published_snapshot" gorm:"type:jsonb;not null;default:'{}';comment:已发布文章完整快照"`
	PublishedAt       *time.Time `json:"published_at" gorm:"type:timestamptz;comment:文章发布时间"`
	MediaState        string     `json:"media_state" gorm:"type:varchar(32);not null;default:'idle';comment:素材状态(idle空闲/preparing准备中/cleanup_pending待补偿)"`
	MediaOperationID  string     `json:"-" gorm:"type:varchar(64);not null;default:'';comment:当前素材操作令牌"`
	MediaOperations   string     `json:"-" gorm:"type:jsonb;not null;default:'[]';comment:当前素材操作及补偿记录"`
}

func (SiteArticle) TableName() string { return "sourcebuild-geo-site-article" }
