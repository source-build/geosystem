-- 在 sitebuilder/sitehost 共用的 PostgreSQL 手动执行，先执行 20261020_site_analytics.sql。
-- 迁移完成后先更新 sitebuilder 清理逻辑，再更新 sitehost 采集逻辑。
BEGIN;

ALTER TABLE "sourcebuild-geo-site-visit-event"
    ADD COLUMN IF NOT EXISTS client_ip INET,
    ADD COLUMN IF NOT EXISTS visitor_hash VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS path VARCHAR(512) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS host VARCHAR(128) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_site_visit_event_project_created ON "sourcebuild-geo-site-visit-event" (project_id, created_at);

COMMENT ON TABLE "sourcebuild-geo-site-visit-event" IS '站点访问事件记录，保留最近90个北京时间自然日';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-event".client_ip IS '可信来源IP，未知为空';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-event".visitor_hash IS '项目级匿名访客摘要，无浏览器标识或历史未知为空串';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-event".path IS '访问页面路径，历史未知为空串';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-event".host IS '访问域名，历史未知为空串';

COMMIT;
