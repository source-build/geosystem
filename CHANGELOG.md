# 更新日志

本项目的所有显著变更都记录在此文件中。格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)。

## [Unreleased]

- 配置文件中的连接信息仍为示例占位，部署时请按实际环境填写。

## [0.1.0] - 2026-12-12

首个开源版本。

### 新增

- **GEO 诊断**：AI 可见度诊断（多平台提及率、竞品分析、引用溯源）、专项诊断（关键词级平台采集与报告）、SEO 检测（官网核验、品牌词独立查询、指定 URL 检测）。
- **内容生产线**：关键词与选题管理、AI 创作任务、创作模板、企业知识库、AI 蒸馏提炼、云空间。
- **AI 建站**：可视化编辑、城市分站、AI 站点优化、站点内容管理（轮播 / 新闻 / 文章免重建发布）、站点访问统计与 `sitemap.xml`。
- **媒体资源发布**：全媒体资源筛选、收藏分组、投稿配置与订单跟踪。
- **多租户 SaaS**：租户管理、定价与倍率、卡密、订单与系统管理。
- **意境 AI**：工作台、商品套图、服饰套图等功能示例（本地演示数据，不执行真实生成）。
- **桌面端对接**：设备管理、AI 平台窗口、无人值守采集、远程桌面控制的完整后端接口与 [DESKTOP-INTEGRATION.md](DESKTOP-INTEGRATION.md) 对接文档。
- **部署工具**：数据库初始化程序（MySQL + PostgreSQL）、etcd 全局配置与默认提示词写入脚本（`code/database/init/etcdconfig`）。
- **文档**：README 快速开始与项目启动指南、面向 AI 代理的 [AGENTS.md](AGENTS.md)。

### 技术栈

- 前端：Vue 3 + TypeScript + Vite + Element Plus + ECharts。
- 后端：Go 微服务（gateway、authentication、user、system、geo、online、sitebuilder、sitehost），MySQL + PostgreSQL + etcd + Redis + RabbitMQ，不依赖 Elasticsearch。
