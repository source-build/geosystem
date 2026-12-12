-- 站点基础访问统计：连接 sitebuilder/sitehost 共用的 PostgreSQL 后手动执行。
-- 本脚本只创建新对象，不修改站点项目、构建、版本或发布状态。
-- IF NOT EXISTS 只便于同版本重跑，不会校正已有同名表结构，请先确认目标库。
BEGIN;

CREATE TABLE IF NOT EXISTS "sourcebuild-geo-site-visit-event" (
    id BIGSERIAL PRIMARY KEY,
    tenant_id VARCHAR(6) NOT NULL,
    creator_user_id BIGINT NOT NULL,
    project_id BIGINT NOT NULL,
    event_id VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_site_visit_event ON "sourcebuild-geo-site-visit-event" (project_id, event_id);
CREATE INDEX IF NOT EXISTS idx_site_visit_event_created ON "sourcebuild-geo-site-visit-event" (created_at);
COMMENT ON TABLE "sourcebuild-geo-site-visit-event" IS '站点访问事件短期去重记录，保留7天';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-event".id IS '记录ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-event".tenant_id IS '租户ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-event".creator_user_id IS '创建用户ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-event".project_id IS '站点项目ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-event".event_id IS '浏览事件标识';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-event".created_at IS '采集时间';

CREATE TABLE IF NOT EXISTS "sourcebuild-geo-site-visit-daily-visitor" (
    id BIGSERIAL PRIMARY KEY,
    tenant_id VARCHAR(6) NOT NULL,
    creator_user_id BIGINT NOT NULL,
    project_id BIGINT NOT NULL,
    date DATE NOT NULL,
    dimension VARCHAR(16) NOT NULL,
    value VARCHAR(512) NOT NULL,
    visitor_hash VARCHAR(64) NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_site_visit_daily_visitor ON "sourcebuild-geo-site-visit-daily-visitor" (project_id, date, dimension, value, visitor_hash);
CREATE INDEX IF NOT EXISTS idx_site_visit_daily_visitor_date ON "sourcebuild-geo-site-visit-daily-visitor" (date);
COMMENT ON TABLE "sourcebuild-geo-site-visit-daily-visitor" IS '站点每日匿名访客去重记录，保留90天';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily-visitor".id IS '记录ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily-visitor".tenant_id IS '租户ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily-visitor".creator_user_id IS '创建用户ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily-visitor".project_id IS '站点项目ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily-visitor".date IS 'Asia/Shanghai统计日期';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily-visitor".dimension IS '维度 total总计 page页面 referrer来源 source推广来源 medium推广媒介 campaign推广活动 device设备 host域名';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily-visitor".value IS '维度值，总计为空串，高基数来源与推广溢出归other';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily-visitor".visitor_hash IS '项目级匿名访客摘要，不保存原始标识或IP';

CREATE TABLE IF NOT EXISTS "sourcebuild-geo-site-visit-daily" (
    id BIGSERIAL PRIMARY KEY,
    tenant_id VARCHAR(6) NOT NULL,
    creator_user_id BIGINT NOT NULL,
    project_id BIGINT NOT NULL,
    date DATE NOT NULL,
    dimension VARCHAR(16) NOT NULL,
    value VARCHAR(512) NOT NULL,
    pv BIGINT NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_site_visit_daily ON "sourcebuild-geo-site-visit-daily" (project_id, date, dimension, value);
CREATE INDEX IF NOT EXISTS idx_site_visit_daily_date ON "sourcebuild-geo-site-visit-daily" (date);
COMMENT ON TABLE "sourcebuild-geo-site-visit-daily" IS '站点每日访问维度汇总，保留90天';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily".id IS '记录ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily".tenant_id IS '租户ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily".creator_user_id IS '创建用户ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily".project_id IS '站点项目ID';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily".date IS 'Asia/Shanghai统计日期';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily".dimension IS '维度 total总计 page页面 referrer来源 source推广来源 medium推广媒介 campaign推广活动 device设备 host域名';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily".value IS '维度值，总计为空串，高基数来源与推广溢出归other';
COMMENT ON COLUMN "sourcebuild-geo-site-visit-daily".pv IS '浏览器页面浏览次数，不等于HTTP请求次数';

CREATE TABLE IF NOT EXISTS "sourcebuild-geo-site-request-daily" (
    id BIGSERIAL PRIMARY KEY,
    tenant_id VARCHAR(6) NOT NULL,
    creator_user_id BIGINT NOT NULL,
    project_id BIGINT NOT NULL,
    date DATE NOT NULL,
    path VARCHAR(512) NOT NULL,
    host VARCHAR(128) NOT NULL,
    requests BIGINT NOT NULL DEFAULT 0,
    not_found BIGINT NOT NULL DEFAULT 0,
    server_errors BIGINT NOT NULL DEFAULT 0,
    duration_ms BIGINT NOT NULL DEFAULT 0,
    max_duration_ms BIGINT NOT NULL DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS uk_site_request_daily ON "sourcebuild-geo-site-request-daily" (project_id, date, path, host);
CREATE INDEX IF NOT EXISTS idx_site_request_daily_date ON "sourcebuild-geo-site-request-daily" (date);
COMMENT ON TABLE "sourcebuild-geo-site-request-daily" IS '站点每日服务端页面请求质量汇总，保留90天';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".id IS '记录ID';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".tenant_id IS '租户ID';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".creator_user_id IS '创建用户ID';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".project_id IS '站点项目ID';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".date IS 'Asia/Shanghai统计日期';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".path IS '规范页面路径或固定错误归类桶，不含查询参数';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".host IS '访问域名';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".requests IS '服务端页面GET请求次数';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".not_found IS '页面404次数';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".server_errors IS '页面5xx次数';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".duration_ms IS '累计服务端响应毫秒，不等于浏览器加载时间';
COMMENT ON COLUMN "sourcebuild-geo-site-request-daily".max_duration_ms IS '最大服务端响应毫秒';

COMMIT;
