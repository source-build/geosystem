# Sitebuilder

AI 建站服务。服务以单进程同时承载 HTTP API、内部 gRPC 服务与异步构建 Worker；三者保持独立接口和职责边界，后续可按生成负载拆为独立部署。

## 当前基础能力

- 租户用户创建、查询和编辑站点项目；
- 保存不可变站点版本，站点源数据为受限区块 JSON；
- 创建带幂等键的构建任务，并在 PostgreSQL 事务中写入构建事件和 Outbox 记录；
- 查询构建状态、事件和构建产物；
- API 与 RPC 均注册到 etcd，启用 OpenTelemetry 基础设施。

## 当前未实现

- Geo 知识库快照 RPC；
- Outbox 发布器与构建消费者；
- 实际模型调用、HTML 渲染、对象存储、预览和发布；
- 自定义域名、计费和外部 Sitebuilder RPC 合约。

## 本地开发配置

服务根目录的 `.env` 与其他服务保持一致，仅提供 `NAMESPACE`、`IP` 和 `PROJECT_ENV`。基础设施连接配置统一维护在 `etc/sitebuilder.yaml`，其中 PostgreSQL 数据库名为 `sitebuilder`。
