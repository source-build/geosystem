<div align="center">

# 蓝鲸GEO 开源版

### GEO 全网可见度优化 × AI 内容生产 × AI 建站 × 权威媒体发布｜Enterprise GEO System

**GEO（Generative Engine Optimization，生成式引擎优化）**：让品牌内容穿透 AI 检索壁垒，
在 DeepSeek / 文心一言 / 豆包 / Kimi / ChatGPT 等 AI 问答中获得更高可见度与引用率

Vue 3 + TypeScript 前端 × Golang 微服务后端（MySQL / PostgreSQL / Redis / RabbitMQ）企业级 GEO 平台

[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](LICENSE)

<sub>GEO System · GEOSystem · GEO Platform · Generative Engine Optimization · AI Visibility Optimization · AI Search Optimization · AI SEO · AEO · Answer Engine Optimization · LLM Visibility · AI Content Marketing · AI Website Builder · Multi-tenant SaaS · Open Source GEO Platform · Golang Microservices · Vue 3 Admin</sub>

<sub>GEO优化 · 生成式引擎优化 · GEO平台 · GEO系统 · AI搜索优化 · AI可见度诊断 · AI品牌监测 · 大模型品牌曝光 · DeepSeek优化 · 豆包优化 · 文心一言优化 · Kimi优化 · ChatGPT优化 · AI内容生产 · AI文章生成 · AI建站 · 智能建站 · 企业官网生成 · 城市分站建站 · 媒体资源发布 · 软文发布 · 新闻源投稿 · 多租户SaaS · 开源GEO系统 · Vue3 Golang全栈开源项目</sub>

</div>

---

**蓝鲸GEO** 是一套面向 GEO（生成式引擎优化）的**企业级 GEO 系统**：覆盖 **AI 可见度诊断 → 关键词/选题 → AI 内容生产（文章 + AIGC 生图/生视频）→ AI 品牌站点建设 → 权威媒体多渠道发布 → 效果追踪** 的完整 GEO 优化闭环，内置**多租户 SaaS 架构、租户自定义定价、模型计费**等商业化能力，可作为 GEO 平台、AI 内容营销系统、企业官网生成系统和企业级中后台二次开发基座。

**Blue Whale GEO** is an enterprise-grade **GEO System (Generative Engine Optimization Platform)** for AI visibility diagnosis, AI search optimization, content generation, AI website building, media publishing, and multi-tenant SaaS operations.

如果你正在寻找**开源的 GEO 优化系统**、**AI 搜索优化平台**、**AI 可见度诊断工具**或**企业级 AI 建站 + 内容生产 + 媒体发布一体化解决方案**，本仓库提供前后端完整源码：支持品牌在 DeepSeek、豆包、文心一言、Kimi、ChatGPT 等 AI 问答中的提及率监测与竞品分析，覆盖关键词选题、AI 文章创作、品牌官网与城市分站建设、全媒体投稿发布和站点访问统计，可作为 GEO 运营平台、AI 内容营销系统和多租户 SaaS 二次开发基座直接部署。

Searching for an **open-source GEO platform**, **AI SEO / AEO tooling**, **AI brand visibility monitoring**, or a full-stack **AI content + website building + media publishing** system? This repository ships the complete Vue 3 + Golang source code, ready to deploy and extend.

---

## 🧭 功能导航

- **核心能力**：[媒体资源发布](#媒体资源发布--全媒体资源库与投稿订单) · [AI 可见度诊断](#ai-可见度诊断--竞品分析与引用溯源) · [GEO 设备管理](#geo-设备管理) · [AI 建站](#ai-建站--品牌站点与可视化编辑器) · [GEO 内容生产](#geo-优化引擎--内容生产与发布) · [系统功能](#系统功能--平台运营与管理) · [意境 AI](#意境-ai-创作工坊--aigc-业务线) · [多租户 SaaS](#多租户-saas)
- **诊断专题**：[专项诊断](#专项诊断) · [SEO 检测](#seo-检测)
- **项目文档**：[系统特性](#-系统特性) · [快速开始](#-快速开始) · [项目启动指南](#项目启动指南) · [技术栈](#-技术栈) · [开源许可](#-开源许可--商业授权) · [贡献指南](CONTRIBUTING.md) · [安全政策](SECURITY.md) · [更新日志](CHANGELOG.md) · [完整源码](#-完整源码--技术支持)

## 🧱 技术栈

### 前端（本仓库）

| 类别 | 技术 |
| --- | --- |
| 框架 | Vue 3.5（`<script setup>`）+ TypeScript |
| 构建 | Vite 8 / Sass / Tailwind CSS |
| UI | Element Plus（主题定制 + 暗色模式） |
| 状态/路由 | Pinia + Vue Router 4（后端动态菜单 + 按钮级权限指令） |
| 可视化 | ECharts / 高德地图 / Vue-Flow（流程图）/ Three.js |
| 网络 | Axios 统一封装（BigInt 兼容、Token 自动续期、业务码统一处理、SSE 实时推送） |
| 存储 | 腾讯云 COS / 阿里云 OSS 双云对象存储 |

### 后端（完整版）

| 类别 | 技术 |
| --- | --- |
| 语言/架构 | **Golang 微服务架构**（服务拆分、独立部署、横向扩展） |
| 数据库 | **MySQL**（核心业务）+ **PostgreSQL**（多租户/复杂查询场景） |
| 缓存 | **Redis**（会话/权限缓存、分布式锁、限流） |
| 消息队列 | **RabbitMQ**（AI 创作任务、发布任务异步解耦） |
| 存储 | 腾讯云 COS / 阿里云 OSS 对象存储 |
| 可观测 | 链路追踪（Tracing）、分布式事务、服务监控、文件日志 |

## 🚀 快速开始

> 🤖 **交给 AI 安装**：对 AI 说「帮我安装 <仓库地址> 这个仓库，运行方式见仓库根目录的 AGENTS.md」，并提供数据库、etcd、Redis、RabbitMQ 和对象存储的连接信息，AI 会据此完成初始化、配置和启动。

蓝鲸GEO 包含 Web 前端、Go 后端和数据库初始化工具。首次部署时，先了解仓库结构，再初始化数据库。

### 项目结构

以下路径均相对于项目根目录：

```sh
# 项目根目录
# ├── webui/              Web 前端项目
# ├── code/               Go 后端项目
# │   └── database/
# │       └── init/       数据库初始化
# │           ├── main.go     初始化程序
# │           ├── etcdconfig/ etcd 全局配置初始化脚本
# │           ├── mysql/      MySQL 初始化 SQL
# │           └── postgresql/ PostgreSQL 初始化 SQL
# ├── static/             README 文档资源，不参与项目运行
# └── README.md           项目说明
```

### 首次初始化数据库

首次部署先准备 MySQL 和 PostgreSQL，将自己的数据库连接填写到 `code/database/init/.env`。从仓库根目录执行以下命令，初始化程序会读取目录中的两套 SQL，并按文件名创建对应数据库、导入表结构和随仓库提供的初始化数据：

```sh
(cd code && go run ./database/init)
```

接着填写 `code/database/init/etcdconfig/main.go` 顶部的部署配置并执行，脚本会写入全局配置空模板和默认提示词：

```sh
(cd code && go run ./database/init/etcdconfig)
```

> 初始化只用于新环境，不要对已有业务数据库重复执行；etcd 配置脚本只创建缺失的键，重复执行安全。完整的依赖、后端配置和前端启动步骤见 [项目启动指南](#项目启动指南)。

## 🌟 系统特性

### 1️⃣ GEO 生成式优化引擎（GEO 系统核心）

- **AI 可见度诊断**：诊断品牌与内容在 DeepSeek、豆包、智谱清言等主流 AI 平台中的提及率、推荐位和引用表现
- **诊断报告中心**：覆盖报告概览、平台表现、问题场景、竞品分析、深度洞察、引用资料与问答明细
- **竞品与差距分析**：对比同赛道品牌的提及次数、平均排位、推荐角度与内容优势，定位品牌认知缺口
- **引用来源溯源**：汇总 AI 回答引用的公开资料与来源站点，为权威内容建设提供依据
- **关键词与选题库**：关键词管理、智能选题与批量生成，构建 GEO 内容策略中台
- **[专项诊断](#专项诊断)**：针对选定关键词，在多个 AI 平台采集回答，对比品牌提及、推荐位置、竞品表现和引用来源。
- **[SEO 检测](#seo-检测)**：在百度、Bing 等搜索结果中检查官网是否出现，查看关键词排名、品牌词独立查询和指定 URL 的表现。
- **[设备管理与远程控制](#geo-设备管理)**：配套桌面端支持 Windows、macOS 等平台，可集中查看设备与 AI 窗口状态。设备在线、相关平台已登录且任务已配置时，可无人值守执行诊断采集；遇到异常，授权人员可从浏览器远程接管。

### 2️⃣ AI 内容生产线

- **AI 创作任务**：关键词 → 选题 → 成文全流程自动化，支持批量创作任务调度
- **创作模板体系**：自定义创作模板、文章分类管理、AI 提示词（Prompt）配置
- **AI 蒸馏提炼**：企业知识内容智能蒸馏，沉淀为高质量创作素材
- **企业知识库 & 画像图库**：知识库统一管理、企业画像素材库，供 AI 创作与建站内容引用

### 3️⃣ AI 建站与品牌内容阵地

- **站点项目管理**：集中管理企业官网、产品落地页与解决方案站点，展示页面、模块、版本和知识库关联状态
- **行业模板广场**：提供企业官网、产品推广、解决方案等场景模板，快速初始化站点结构
- **可视化模块编辑**：支持页面切换、模块增删排序、显隐控制、内容字段编辑与站点基础信息配置
- **SEO 与构建流程**：配置 SEO 标题、描述、Logo 和站点图标，查看构建状态、版本与历史记录
- **城市分站**：以总站为基础创建城市分站，补充本地业务资料，各分站可独立编辑、构建和发布。
- **AI 站点优化**：基于已确认版本发起对话式优化，在同一页面预览修改结果，确认后保存为新版本并按需发布。
- **持续内容管理**：站点上线后仍可维护轮播、新闻和文章；文章发布后，线上列表与详情更新，无需重新构建整站。
- **站点访问统计**：查看浏览量（PV）、访客数（UV）、访问趋势、热门页面、访问来源和请求质量。
- **内置统计与 SEO 标记**：托管站点启用统计后自动注入访问脚本；建站流程生成页面标题、描述与语义化结构，模板可生成 Open Graph 和 JSON-LD，托管服务提供 `sitemap.xml`。

### 4️⃣ 意境 AI 创作工坊（AIGC）

> 本项目内的意境 AI 仅展示部分功能示例，可浏览演示案例、作品和算力页面，不会实际生成、上传或扣费。下列完整创作能力需咨询正式商业版。

- **AI 生图 / 生视频 / AI 绘图**：文生图、图生图、视频生成，多模型接入
- **AI 商品套图**：电商商品主图、详情页套图一键生成，电商专区场景化模板
- **AI 服饰套图**：服装模特试穿、场景换装批量出图
- **作品与任务中心**：作品管理、异步任务队列、算力中心统一计量

### 5️⃣ 全媒体资源发布引擎

- **六类媒体资源库**：覆盖网媒、自媒体、公众号、微博、小红书与短视频达人资源
- **精细化媒体筛选**：按平台、门户、行业、地区、粉丝量、价格、收录能力与媒体属性组合筛选
- **媒体收藏与分组**：按投放计划整理候选媒体，快速复用常用资源组合
- **多形态投稿配置**：支持选择稿件、配置图文或视频素材、填写投稿要求并核算投放费用
- **投稿订单追踪**：按媒体类型、订单状态和下单时间检索，查看出稿进度、三方状态与订单详情

### 6️⃣ 多租户 SaaS 架构

- **租户体系**：租户管理、租户账户、租户套餐、独立登录域与登录方式配置
- **租户自定义定价**：定价配置、租户套餐组合、模型倍率 / 租户倍率管理，一套系统支持多种售卖模式
- **用户充值与卡密**：租户可为所属用户充值算力，也可生成不同面额的卡密供用户自助兑换
- **企业组织**：部门管理、人员管理、企业账户，支持租户内组织架构隔离

### 7️⃣ 计费与商业化

- **模型计费**：多 AI 模型渠道管理（模型管理 / 渠道管理 / 功能管理）、模型倍率设置、算力历史与用量审计
- **订单与支付**：订单中心、支付宝支付配置、卡密（兑换码）体系
- **套餐售卖**：租户套餐 + 自定义定价组合售卖

### 8️⃣ 企业级后台基座

- **权限体系**：RBAC 用户 / 角色 / 菜单 / 按钮级权限、角色继承、资源映射、IP 管控
- **系统配置中心**：系统参数、客服配置、对象存储（OSS / COS）、网关与第三方能力接入
- **运维可观测**：服务监控、文件日志、链路追踪（Tracing）、分布式事务配置
- **可视化仪表盘**：高德地图数据大屏、多维度运营指标
- **[系统功能展示](#系统功能--平台运营与管理)**：运营配置、模型与算力、订单、权限和菜单管理独立于 GEO 内容创作与发布流程。

## 📸 产品功能与效果图

> 以下截图展示蓝鲸GEO 的主要界面和操作流程。业务功能需按部署配置与账号权限使用；意境 AI 部分为功能示例。

### 媒体资源发布 · 全媒体资源库与投稿订单

聚合网媒、自媒体、公众号、微博、小红书和短视频等媒体资源，提供多维筛选、媒体收藏、稿件选择、投稿配置及订单进度追踪能力。

<p>
  <a href="static/fb-1.png"><img src="static/fb-1.png" width="48%" alt="媒体资源库与网媒筛选" /></a>
  <a href="static/fb-2.png"><img src="static/fb-2.png" width="48%" alt="小红书媒体投稿配置" /></a>
</p>

<p>
  <a href="static/fb-3.png"><img src="static/fb-3.png" width="48%" alt="短视频达人资源筛选" /></a>
  <a href="static/fb-4.png"><img src="static/fb-4.png" width="48%" alt="媒体投稿订单与进度追踪" /></a>
</p>

<p>
  <a href="static/fb-5.png"><img src="static/fb-5.png" width="48%" alt="媒体投稿订单详情" /></a>
</p>

### AI 可见度诊断 · 竞品分析与引用溯源

诊断报告从品牌提及率、平台表现、竞品差距、问题场景和引用来源等维度呈现 GEO 表现，帮助企业识别 AI 搜索中的内容缺口与优化方向。

<p>
  <a href="static/zd-0.png"><img src="static/zd-0.png" width="48%" alt="AI 品牌可见度诊断" /></a>
  <a href="static/zd-4.png"><img src="static/zd-4.png" width="48%" alt="GEO 内容选题" /></a>
</p>

<p>
  <a href="static/zd-2.png"><img src="static/zd-2.png" width="48%" alt="GEO 诊断报告概览与平台表现" /></a>
  <a href="static/zd-1.png"><img src="static/zd-1.png" width="48%" alt="GEO 诊断竞品分析" /></a>
</p>

<p>
  <a href="static/zd-5.png"><img src="static/zd-5.png" width="48%" alt="GEO 内容选题" /></a>
  <a href="static/zd-3.png"><img src="static/zd-3.png" width="48%" alt="GEO 诊断引用资料溯源" /></a>
</p>

### 专项诊断

当你已经有一组需要验证的品牌词、产品词或业务选题时，可以用专项诊断追踪这些词在不同 AI 平台上的表现。它关注的是 **AI 回答里有没有提到品牌、推荐了谁、依据哪些来源**，适合用来复查重点关键词、对比竞品和确定下一步的内容建设方向。

#### 选择关键词和 AI 平台

从关键词库选择要诊断的词，再勾选需要对比的 AI 平台。提交前可以查看关键词数、已选平台、预计采集量和算力消耗。系统针对同一批关键词采集不同平台的回答，便于横向比对。

<p>
  <a href="static/special-diagnosis-01.png"><img src="static/special-diagnosis-01.png" width="48%" alt="专项诊断：选择关键词和 AI 平台" /></a>
  <a href="static/special-diagnosis-02.png"><img src="static/special-diagnosis-02.png" width="48%" alt="专项诊断：调整参与诊断的 AI 平台" /></a>
</p>

#### 跟踪任务和关键词结果

在专项诊断报告列表中查看任务状态、执行进度、算力和 Token 用量。进入任务详情后，可以逐个检查关键词的品牌提及情况、各平台表现和分析摘要，定位需要进一步打开查看的报告。

<p>
  <a href="static/special-diagnosis-03.png"><img src="static/special-diagnosis-03.png" width="48%" alt="专项诊断：报告列表与任务进度" /></a>
  <a href="static/special-diagnosis-04.png"><img src="static/special-diagnosis-04.png" width="48%" alt="专项诊断：按关键词查看诊断结果和平台表现" /></a>
</p>

#### 核对关键结论与引用证据

单个关键词报告汇总品牌认知、提及情况和需要留意的内容缺口。遇到需要验证的结论，可以查看平台引用的搜索与文章链接，分清是来源不足、平台回答不同，还是品牌在回答中没有被推荐。

<p>
  <a href="static/special-diagnosis-05.png"><img src="static/special-diagnosis-05.png" width="48%" alt="专项诊断：单个关键词的报告概览与核心结论" /></a>
  <a href="static/special-diagnosis-06.png"><img src="static/special-diagnosis-06.png" width="48%" alt="专项诊断：各平台的引用与搜索来源" /></a>
</p>

#### 比较平台差异和原始回答

报告将平台间的意见分歧、优先排查线索和平台表现分开呈现，并保留原始回答供核对。可导出 PDF，便于复盘和团队沟通。

<p>
  <a href="static/special-diagnosis-07.png"><img src="static/special-diagnosis-07.png" width="48%" alt="专项诊断：平台分歧、优先排查与原始回答" /></a>
  <a href="static/special-diagnosis-08.png"><img src="static/special-diagnosis-08.png" width="48%" alt="专项诊断：各平台表现与回答详情" /></a>
</p>

### SEO 检测

SEO 检测回答的是 **官网和品牌内容在传统搜索结果里有没有出现、出现在哪个位置**。它和专项诊断互补：专项诊断看 AI 如何回答，SEO 检测看搜索引擎能否找到官网、品牌和指定内容。

#### 设置检测目标

输入官网地址和品牌名称，添加需要检查的关键词，选择百度或 Bing，并配置本次检测的搜索深度。还可以加入要核查的文章 URL；品牌词会单独查询，便于区分品牌搜索与业务关键词的结果。

<p>
  <a href="static/seo-diagnosis-01.png"><img src="static/seo-diagnosis-01.png" width="48%" alt="SEO 检测：检测入口与官网地址" /></a>
  <a href="static/seo-diagnosis-02.png"><img src="static/seo-diagnosis-02.png" width="48%" alt="SEO 检测：配置关键词、搜索引擎、检测深度和指定 URL" /></a>
</p>

#### 查看报告和搜索证据

报告列表显示检测对象、搜索引擎、任务状态和查询进度。报告详情可查看官网是否出现及其位置、关键词查询明细、品牌独立查询结果、常见竞争域名和指定 URL 的命中情况。**未发现官网**只表示在本次已核验的结果范围内没有匹配到；查询失败或无法确认的结果会区分展示。

<p>
  <a href="static/seo-diagnosis-03.png"><img src="static/seo-diagnosis-03.png" width="48%" alt="SEO 检测：历史检测报告与执行进度" /></a>
  <a href="static/seo-diagnosis-04.png"><img src="static/seo-diagnosis-04.png" width="48%" alt="SEO 检测：官网核验、品牌独立查询与搜索结果详情" /></a>
</p>

### GEO 设备管理

配套桌面端支持 Windows、macOS 等平台，提供设备绑定、运行状态查看及多 AI 平台任务协同。每个 AI 平台窗口使用独立的浏览器指纹，并支持为每个窗口单独设置代理 IP，实现运行环境隔离与灵活配置。

<p>
  <a href="static/sb-1.png"><img src="static/sb-1.png" width="48%" alt="GEO 设备管理" /></a>
  <a href="static/sb-3.png"><img src="static/sb-3.png" width="48%" alt="GEO 桌面端运行总览" /></a>
</p>

<p>
  <a href="static/sb-4.png"><img src="static/sb-4.png" width="48%" alt="GEO 桌面端平台窗口" /></a>
</p>

#### 设备详情与窗口管理

在设备管理中查看已绑定设备的在线状态、运行环境与窗口列表。选中某个窗口后，可以查看窗口配置、资源使用情况和各 AI 平台的登录状态。采集任务没有响应时，可先确认是设备离线、窗口未启动，还是相关平台尚未登录。

<p>
  <a href="static/device-management-01.png"><img src="static/device-management-01.png" width="48%" alt="设备管理：设备详情、窗口信息和 AI 平台登录状态" /></a>
</p>

#### 远程桌面控制

对已绑定、在线且有权操作的设备，可以从设备管理页打开远程会话，在浏览器中查看桌面客户端的实时画面。会话中可切换客户端主窗口和已开放的 AI 窗口，并向可控窗口发送鼠标和键盘操作。处理完成后，可直接断开会话。

**支持远程控制，实现无人值守运行。** 设备保持在线、所需平台已登录且任务配置完成后，桌面端可自动执行诊断采集，无需人员守在设备旁。遇到登录过期、任务异常等需要人工处理的情况，授权人员可按需从浏览器远程接管，不必到设备现场。

这个入口适合远程确认客户端运行状态、查看任务窗口是否正常，以及排查平台登录或任务执行问题。是否能够建立会话，取决于设备状态、网络连通性和客户端的远程控制配置。

<p>
  <a href="static/device-management-02.png"><img src="static/device-management-02.png" width="48%" alt="远程桌面控制：查看桌面客户端主窗口" /></a>
  <a href="static/device-management-03.png"><img src="static/device-management-03.png" width="48%" alt="远程桌面控制：切换并查看多平台 AI 窗口" /></a>
</p>

### AI 建站 · 品牌站点与可视化编辑器

**不是只生成一张静态页面，而是交付一个可持续运营的站点。** 上线后仍可在后台管理首页轮播、新闻和文章；文章发布后，线上列表和详情随之更新，无需重新构建整站。托管站点还内置访问统计和 SEO 基础能力，不必在每个页面手动添加统计脚本和搜索标记。

**AI 建站是什么？** 它是面向 GEO 场景的智能站点生产工具，可将企业知识库中的品牌介绍、产品服务、解决方案、客户案例和常见问题，按照行业模板组织成结构清晰、可持续维护的品牌官网、产品落地页或解决方案站点。

**建设目的是什么？** 帮助企业快速建立由自己掌控的权威内容阵地，把分散的业务资料沉淀为可被搜索引擎和 AI 问答平台理解、抓取与引用的网页内容，为 GEO 优化提供稳定、可信的内容来源。

**能够起到什么作用？**

- 承载核心关键词、产品信息、解决方案、案例与 FAQ，形成体系化的品牌知识页面
- 配合 GEO 诊断结果持续补充内容缺口，提高品牌在 AI 搜索与问答场景中的可发现性和引用机会
- 统一配置站点 SEO 标题、描述、Logo 和页面结构，减少传统建站的设计与开发成本
- 将“诊断 → 内容生产 → 站点承载 → 媒体发布”连接成完整的 GEO 内容增长闭环

系统支持行业模板初始化、页面与模块编排、知识库关联、版本管理及构建状态查看，并提供可视化编辑器完成站点内容维护。

<p>
  <a href="static/jz-1.png"><img src="static/jz-1.png" width="48%" alt="AI 建站项目管理" /></a>
  <a href="static/jz-3.png"><img src="static/jz-3.png" width="48%" alt="AI 建站可视化编辑器" /></a>
</p>

**AI 生成站点效果示例**：系统根据品牌资料、页面模块和视觉配置生成可直接浏览的完整站点页面，用于承载品牌定位、核心业务、GEO 方法论、客户案例及转化入口。

<p>
  <a href="static/23.png"><img src="static/23.png" width="48%" alt="AI 生成的 GEO 品牌站点效果" /></a>
</p>

#### 项目管理与城市分站

在站点项目页集中查看总站和分站，并进入编辑、构建记录、内容管理、访问统计与 AI 优化。创建城市分站时，分站继承总站当前草稿与品牌设置，再按城市补充服务覆盖范围、本地业务、目标客户和地区案例等资料。各城市分站可独立编辑、构建和发布，不必为每个城市从零搭建，也不必让所有城市共用完全相同的内容。

<p>
  <a href="static/sitebuilder-01.png"><img src="static/sitebuilder-01.png" width="48%" alt="AI 建站：站点项目和各项管理入口" /></a>
  <a href="static/sitebuilder-02.png"><img src="static/sitebuilder-02.png" width="48%" alt="城市分站：选择城市并录入本地业务资料" /></a>
</p>

#### 可视化编辑与 AI 站点优化

在可视化编辑器中配置页面模块、品牌信息和 SEO 字段，查看构建状态、发布状态和历史版本。已有已确认版本后，可发起 **AI 站点优化**会话，用自然语言提出调整要求，例如改写首页文案、调整模块布局或优化某个页面。预览并确认后，优化结果保存为新版本；**保存优化版本不会覆盖编辑器草稿，也不会自动替换线上站点**，需另行发布。

<p>
  <a href="static/sitebuilder-03.png"><img src="static/sitebuilder-03.png" width="48%" alt="站点编辑器：模块配置、发布状态与构建历史" /></a>
  <a href="static/sitebuilder-04.png"><img src="static/sitebuilder-04.png" width="48%" alt="AI 站点优化：对话、执行状态和页面预览" /></a>
</p>

#### 内容管理与站点访问统计

**站点不是一次构建后就固定不变的纯静态页面。** 页面结构和版本由站点编辑器管理；轮播内容、新闻和文章则可在后台持续维护。支持配置轮播分组与素材，在站点内新建新闻和文章，也可以从文章库复制内容作为草稿。保存草稿不影响线上内容；文章发布后，线上文章列表与详情会更新，**无需重新构建整站**。

站点上线后，可在访问统计中按时间范围查看 **PV、UV、每日访问趋势、热门页面与来源分布**，并通过请求质量和访问明细排查异常。团队可以据此判断哪些内容有人读，再决定优先更新哪些页面或文章。

- **访问统计脚本自动注入**：启用统计后，托管服务在返回已发布的 HTML 页面时自动注入统计脚本，采集页面路径、访问来源和 UTM 渠道等信息。无需逐页埋点，数据会汇总到对应站点的统计后台。
- **内置 SEO 友好代码**：建站流程使用页面专属的标题、描述和语义化标题结构；模板渲染还可生成 Open Graph 分享标签和 JSON-LD 结构化数据。托管服务提供 `sitemap.xml`，将站点页面与已发布文章纳入站点地图，方便搜索引擎发现和理解内容。这些能力有助于抓取和展示，不保证收录或排名。

<p>
  <a href="static/sitebuilder-05.png"><img src="static/sitebuilder-05.png" width="48%" alt="站点内容管理：轮播内容与新闻文章入口" /></a>
  <a href="static/sitebuilder-06.png"><img src="static/sitebuilder-06.png" width="48%" alt="站点访问统计：浏览量、访客数、热门页面和访问来源" /></a>
</p>

### GEO 优化引擎 · 内容生产与发布

<p>
  <a href="static/3.png"><img src="static/3.png" width="48%" alt="AI创作任务" /></a>
  <a href="static/4.png"><img src="static/4.png" width="48%" alt="企业知识库" /></a>
</p>

<p>
  <a href="static/22.png"><img src="static/22.png" width="48%" alt="AI创作任务" /></a>
  <a href="static/24.png"><img src="static/24.png" width="48%" alt="选词管理" /></a>
</p>

<p>
  <a href="static/25.png"><img src="static/25.png" width="48%" alt="关键词" /></a>
  <a href="static/26.png"><img src="static/26.png" width="48%" alt="关键词" /></a>
</p>

<p>
  <a href="static/27.png"><img src="static/27.png" width="48%" alt="云空间" /></a>
  <a href="static/28.png"><img src="static/28.png" width="48%" alt="文章管理" /></a>
</p>

<p>
  <a href="static/29.png"><img src="static/29.png" width="48%" alt="智能发布任务" /></a>
  <a href="static/31.png"><img src="static/31.png" width="48%" alt="创建智能发布任务" /></a>
</p>

<p>
  <a href="static/30.png"><img src="static/30.png" width="48%" alt="创建智能发布详情" /></a>
  <a href="static/10.png"><img src="static/10.png" width="48%" alt="内容发布管理" /></a>
</p>

### 系统功能 · 平台运营与管理

平台后台用于配置运营功能、管理模型与算力、处理订单，以及维护组织、菜单和权限。运营数据大屏用于查看平台运营指标，与 GEO 内容创作和发布流程分开。

<p>
  <a href="static/11.png"><img src="static/11.png" width="48%" alt="GEO 运营功能" /></a>
  <a href="static/15.png"><img src="static/15.png" width="48%" alt="模型与算力管理" /></a>
</p>

<p>
  <a href="static/16.png"><img src="static/16.png" width="48%" alt="订单与商业化能力" /></a>
  <a href="static/18.png"><img src="static/18.png" width="48%" alt="企业级系统管理" /></a>
</p>

<p>
  <a href="static/19.png"><img src="static/19.png" width="48%" alt="运营数据大屏" /></a>
  <a href="static/9.png"><img src="static/9.png" width="48%" alt="系统菜单管理" /></a>
</p>

<p>
  <a href="static/system-feature-01.png"><img src="static/system-feature-01.png" width="48%" alt="系统功能截图 1" /></a>
  <a href="static/system-feature-02.png"><img src="static/system-feature-02.png" width="48%" alt="系统功能截图 2" /></a>
</p>

<p>
  <a href="static/system-feature-03.png"><img src="static/system-feature-03.png" width="48%" alt="系统功能截图 3" /></a>
  <a href="static/system-feature-04.png"><img src="static/system-feature-04.png" width="48%" alt="系统功能截图 4" /></a>
</p>

<p>
  <a href="static/system-feature-05.png"><img src="static/system-feature-05.png" width="48%" alt="系统功能截图 5" /></a>
</p>

### 意境 AI 创作工坊 · AIGC 业务线

<p>
  <a href="static/2-1.png"><img src="static/2-1.png" width="48%" alt="意境 AI 创作广场" /></a>
  <a href="static/2-2.png"><img src="static/2-2.png" width="48%" alt="AI 商品套图" /></a>
</p>

<p>
  <a href="static/2-3.png"><img src="static/2-3.png" width="48%" alt="AI 服饰套图" /></a>
</p>

### 多租户 SaaS

支持 SaaS 多租户模式，平台可统一管理租户、用户、功能和基础资源，并通过供货价、租户倍率、模型倍率等多层定价机制控制成本与利润。租户也可以配置自己的售价和套餐，并直接为所属用户充值算力。

**卡密管理**：租户可生成不同算力面额的充值卡密，用户兑换后即可完成算力充值；卡密的使用状态、兑换用户和兑换时间均可追踪，方便租户进行销售、活动发放与客户充值。

<p>
  <a href="static/zh-5.png"><img src="static/zh-5.png" width="48%" alt="租户创建与管理" /></a>
  <a href="static/zh-2.png"><img src="static/zh-2.png" width="48%" alt="多租户用户管理" /></a>
</p>

<p>
  <a href="static/zh-6.png"><img src="static/zh-6.png" width="48%" alt="租户账户与用户充值" /></a>
  <a href="static/zh-7.png"><img src="static/zh-7.png" width="48%" alt="租户模型倍率与多层定价" /></a>
</p>

<p>
  <a href="static/zh-8.png"><img src="static/zh-8.png" width="48%" alt="租户功能与套餐配置" /></a>
  <a href="static/zh-10.png"><img src="static/zh-10.png" width="48%" alt="租户卡密管理" /></a>
</p>

<p>
  <a href="static/zh-9.png"><img src="static/zh-9.png" width="48%" alt="租户媒体资源配置" /></a>
  <a href="static/zh-4.png"><img src="static/zh-4.png" width="48%" alt="租户业务订单管理" /></a>
</p>

<p>
  <a href="static/zh-3.png"><img src="static/zh-3.png" width="48%" alt="多租户城市与区域配置" /></a>
  <a href="static/zh-1.png"><img src="static/zh-1.png" width="48%" alt="多租户基础配置" /></a>
</p>

---

## 项目启动指南

推荐的启动顺序：**准备依赖 → 初始化数据库 → 配置后端 → 启动服务 → 启动前端**。下列命令以本地开发为例，`code/`、`webui/` 均相对于仓库根目录。

### 1. 准备运行依赖

| 依赖 | 用途 |
| --- | --- |
| Go 1.27.1 或兼容工具链 | 后端采用 Go Workspace，版本以 [`code/go.work`](code/go.work) 为准 |
| Node.js 22.12+、pnpm | 安装并运行 Vue / Vite 前端 |
| MySQL、PostgreSQL | 分别承载账号、权限等业务数据，以及诊断任务与报告、建站等数据 |
| etcd v3 | 服务注册与发现、全局配置 |
| Redis | 缓存、状态与任务协调 |
| RabbitMQ | 诊断、内容创作、建站等异步任务 |
| S3 兼容对象存储 | 云盘、上传素材和站点构建产物；启动相关服务前要填写端点和访问凭据 |

先确保这些服务可从 Go 服务所在机器访问。AI 模型、媒体供应商、桌面采集设备等属于业务侧配置：启动成功不代表所有第三方能力已经开通。

### 2. 初始化数据库

1. 在 `code/database/init/.env` 填写 `MYSQL_HOST`、`MYSQL_PORT`、`MYSQL_USER`、`MYSQL_PASSWORD`、`PGURL`。`PGURL` 可连接 PostgreSQL 的管理库（通常为 `postgres`）；初始化账号需要有创建数据库和导入数据的权限。
2. 从仓库根目录执行：

   ```bash
   (cd code && go run ./database/init)
   ```

   程序读取 [`mysql/`](code/database/init/mysql/) 和 [`postgresql/`](code/database/init/postgresql/) 中的 SQL，按文件名创建数据库并导入。也可以自行创建目标库，再导入对应 SQL，保持库名与服务配置一致。
3. 初始化成功后，为后端各服务填写运行账号与库名。初始化 SQL 不等于开通登录账号；请准备对应的管理员或租户账号及权限。

> 已有数据的环境不要重新执行全量初始化。若 MySQL 已全部初始化、只有 PostgreSQL 初始化中断，可核对目标库后使用 `(cd code && go run ./database/init -resume-postgres)` 续跑；已有对象的库不会被覆盖。

### 3. 配置后端

- 在 `code/service/` 各服务的 `etc/*.yaml`、`api/etc/*.yaml` 或 `rpc/etc/*.yaml` 中填写连接配置。数据库、etcd、Redis、RabbitMQ 等连接字段默认留空，各行注释标注了需填写的内容；各服务的数据库名已与初始化结果对应，保持不变。
- 为同一套部署统一设置 `NAMESPACE` 和 `PROJECT_ENV`（本地使用 `development`）；如服务自动探测的地址不适合注册，再通过 `IP` 指定其他服务可访问的地址。可通过服务目录的 `.env` 或进程环境变量设置。不要把不同环境注册到同一个命名空间。
- 填写 `code/database/init/etcdconfig/main.go` 顶部的部署配置（etcd 地址、命名空间、Redis），执行：

  ```sh
  (cd code && go run ./database/init/etcdconfig)
  ```

  脚本写入 `global.json` 空模板和默认提示词（etcd + Redis），已存在则跳过。注意：
  - `storage.s3` 必须补齐，否则 system、user、sitebuilder、sitehost 启动失败；`ai_config` 影响生成功能，不影响启动。
  - JWT 签名在网关 `etc/gateway.yaml` 的 `Jwt.signing` 与 user 服务 `jwt.signing`，两边保持一致。

- 如需访问已发布站点，为 `sitebuilder` 和 `sitehost` 设置相同的 `SITE_HOST_BASE_DOMAIN`，将该域名下的站点子域名经反向代理指向 `sitehost`，并保留请求的 `Host`。两个服务要使用同一套建站数据库与构建产物存储。`sitehost` 的监听地址可通过 `SITEHOST_ADDR` 配置。

#### etcd 配置键与数据结构

服务本地 YAML 的同名配置优先于 `global.json`；`global.json` 用于集中存放各服务共享的业务配置。以下 `<NAMESPACE>` 以 `.env` 中的取值为准（如 `sourcebuild`）。

| etcd 键 | 内容 | 必需性 |
| --- | --- | --- |
| `/<NAMESPACE>/config/global.json` | 全局业务配置，结构见下；可用 `code/database/init/etcdconfig` 写入空模板 | 启动必需 |
| `/<NAMESPACE>/config/prompts` | 诊断与创作的提示词模板，已随配置脚本写入默认值 | 使用默认值即可，调整时在后台「设置 → 提示词配置」维护 |
| `/<NAMESPACE>/sourcebuild-geo/settings/media-resources` | 媒体资源平台 Token，结构 `{"token":"mr_..."}` | 使用媒体资源发布功能时必需；可在后台「设置 → 媒体资源配置」页面保存，无需手工写 etcd |
| `/<NAMESPACE>/scheduler/...`、服务注册键等 | 定时任务调度、服务注册、接口资源映射等 | 服务运行时自动写入，无需手工配置 |

`global.json` 主要字段（值为占位示例，按实际环境填写）：

```json
{
  "ai_config": {
    "master":    { "provider": "", "model": "", "base_url": "", "api_key": "", "max_tokens": "" },
    "secondary": { "provider": "", "model": "", "base_url": "", "api_key": "", "max_tokens": "" },
    "pool": [
      { "name": "", "provider": "", "model": "", "base_url": "", "api_key": "", "max_tokens": "" }
    ],
    "special_diagnosis_pool": [
      { "name": "", "provider": "", "model": "", "base_url": "", "api_key": "", "max_tokens": "",
        "task_concurrency": 0, "global_concurrency": 0 }
    ]
  },
  "captcha": {
    "login": {
      "enabled": true, "background_image_url": "",
      "challenge_expire_seconds": 0, "init_interval_seconds": 0, "init_max_count": 0,
      "init_window_seconds": 0, "max_verify_attempts": 0, "offset_tolerance": 0, "token_expire_seconds": 0
    }
  },
  "customer-service": { "link": "" },
  "examine": { "alipay_mp": { "is": false }, "wx_mp": { "is": false } },
  "idAuth": { "use": "", "platforms": { "aliyunmarket": { "apiurl": "", "appcode": "" } } },
  "ip-limit": { "sms-verify-code-max-send-count": 0 },
  "jaeger": { "allowed_user_ids": [1] },
  "otel": {
    "enabled": true, "exporter": "otlp", "otlp": { "endpoint": "" },
    "sample_ratio": 0.1, "mysql_enabled": true, "redis_enabled": true, "ui_url": ""
  },
  "pricing": {
    "ai_diagnose_task_price": 0, "ai_diagnose_task_optimize_price": 0, "seo_diagnose_task_price": 0,
    "special_diagnose_task_price": 0, "ai_distillation_extension_price": 0,
    "ai_creation_base_price": 0, "ai_creation_per_article_price": 0,
    "site_build_base_price": 0, "site_build_free_pages": 0,
    "site_build_extra_page_price": 0, "site_refinement_page_price": 0
  },
  "sms": {
    "use": "", "multi": false,
    "platforms": {
      "smsbao": { "url": "", "user": "", "apikey": "", "sign": "" },
      "submail": { "appid": "", "appkey": "" }
    }
  },
  "storage": {
    "use": "",
    "s3": { "endpoint": "", "access_key_id": "", "access_key_secret": "", "bucket": "", "region": "", "url": "" }
  }
}
```

字段说明：

- `ai_config`：AI 模型调用配置，诊断、内容创作、专项诊断和建站优化都从这里取模型；`pool` 供普通任务轮询，`special_diagnosis_pool` 供专项诊断并发控制。
- `pricing`：各业务功能的计费定价，单位为元，直接作为任务预扣金额使用。
- `captcha.login` / `sms`：登录滑块验证码与短信服务配置。
- `storage`：S3 兼容对象存储；`storage.use` 选择启用的存储类型。
- `otel`：链路追踪开关与导出地址；生产环境采样率取 `sample_ratio`。
- `examine`、`idAuth`、`customer-service`、`ip-limit`、`jaeger.allowed_user_ids`：登录方式开关（`examine.wx_mp.is` / `examine.alipay_mp.is`）、实人认证、客服链接、短信 IP 限流和 Jaeger 代理访问白名单。
- 从已有环境的共享配置中可能见到 `cemamarketing`、`logistics`、`gateway.lanurl`、`gateway.notify`、`transaction.dtm_addr` 等字段，本项目当前代码不读取，可以不配置。

> 诊断与创作的提示词模板随配置脚本预置了默认值，日常在后台「设置 → 提示词配置」中维护：保存后写入 etcd 的 `/<NAMESPACE>/config/prompts` 并缓存到 Redis 供各服务读取；配置主站信息后也可使用「同步主站提示词」一键拉取。

### 4. 生成服务间 gRPC 证书

后端各服务之间的 gRPC 通信启用 mTLS，仓库不附带证书，首次部署需自行生成：

```sh
bash code/scripts/gen-certs.sh
```

脚本用 OpenSSL 创建自建 CA，并为 authentication、gateway、geo、online、sitebuilder、system、user 各生成一套 `keys/` 证书（`ca.crt`、`server.crt/key`、`client.crt/key`）。默认 SAN 包含 `sourcebuild.cn`、`localhost`、`127.0.0.1`，与各服务 YAML 的 `gRPC.serverNameOverride` 对应；自定义域名可用 `SAN="DNS:your.domain" bash code/scripts/gen-certs.sh`。已存在的证书默认跳过，`FORCE=1` 强制覆盖。生产环境建议换成正式 CA 签发的证书；也可以把本节交给 AI 协助处理。

### 5. 启动后端服务

**每条命令都从仓库根目录执行，并放在独立终端中运行。** 启动时先运行 system RPC，再运行 system API。system RPC 负责接收各 API 服务上报的路由；如果它还没启动，其他 API 服务可能记录路由上报失败，但这不会阻止那些服务本身运行。首次部署时，必须等 system API 将接口资源映射写入 etcd，再启动 authentication RPC，因为认证服务启动时依赖这个键。系统服务就绪后，依次启动其余 RPC、业务 API、在线服务与建站服务、站点托管，最后启动网关。各服务会按各自目录的相对路径加载 YAML 和 `.env`，不要把所有 `go run` 命令都改成从 `code/` 目录直接执行。

| 阶段 | 服务 | 命令 |
| --- | --- | --- |
| 系统服务（先启动） | system RPC、system API | `(cd code/service/system && go run ./rpc)`<br>`(cd code/service/system && go run ./api)` |
| RPC | 认证、用户、GEO | `(cd code/service/authentication && go run ./rpc)`<br>`(cd code/service/user && go run ./rpc)`<br>`(cd code/service/geo && go run ./rpc)` |
| API | 认证、用户、GEO | `(cd code/service/authentication && go run ./api)`<br>`(cd code/service/user && go run ./api)`<br>`(cd code/service/geo && go run ./api)` |
| 业务服务 | 在线设备、AI 建站 | `(cd code/service/online && go run .)`<br>`(cd code/service/sitebuilder && go run .)` |
| 站点托管 | 已发布站点访问与统计 | `(cd code/service/sitehost && go run .)` |
| 网关 | 管理端与业务端 API 入口 | `(cd code/service/gateway && go run .)` |

查看各服务日志，确认没有数据库、消息队列或全局配置错误，并检查需要注册的 API / RPC 是否进入相同的 etcd 命名空间。网关默认监听 `9191`。

### 6. 启动前端并登录

```bash
cd webui
pnpm install
pnpm dev
```

打开 [http://localhost:5050](http://localhost:5050)。系统有两个登录入口，默认账号随数据库初始化写入：

| 入口 | 用途 | 默认账号 |
| --- | --- | --- |
| [http://localhost:5050/adm/sl](http://localhost:5050/adm/sl) | 超级管理员登录 | `admin` / `123456` |
| [http://localhost:5050/adm/login](http://localhost:5050/adm/login) | 租户登录 | 租户「源构互联」，`13666666666` / `123456` |

> 默认密码仅供首次登录，上线前请及时修改。开发环境将 `/api` 请求代理到 `http://localhost:9191`；如果改变了网关地址或端口，请同步修改 [`webui/vite.config.ts`](webui/vite.config.ts) 的代理目标。仪表盘地图如需使用高德 JS API，请按部署要求配置地图 Key。

部署静态前端时可在 `webui/` 执行 `pnpm build`，发布生成的 `dist/`，并将 `/api` 转发到网关（去掉 `/api` 前缀）。部署代理需支持项目用到的 WebSocket 与 SSE，前端的非文件路由需回退到 `index.html`。

## 🖥 桌面端说明

本系统配套桌面端（Windows / macOS），用于设备管理、AI 平台窗口（独立指纹与代理）、无人值守诊断采集和远程桌面控制。<font color="red"><b>桌面端项目未包含在本开源仓库中</b></font>，可选择以下方式获得：

| 方式 | 说明 |
| --- | --- |
| 商业版授权 | 联系获得商业版授权，即提供含桌面端在内的全套服务与支持 |
| 自行实现桌面端 | 后端与桌面端交互的接口已全部提供（REST、WebSocket、WebRTC 信令），对接文档见 [DESKTOP-INTEGRATION.md](DESKTOP-INTEGRATION.md)；也可以把该文档交给 AI，让 AI 协助完成桌面端开发 |
| 自行接入 AI 平台 API | 服务端的模型调用接入点已提供（etcd `global.json` 的 `ai_config`，支持 OpenAI 兼容接口），可自行接入模型服务，同样可以让 AI 协助配置 |

## 📜 开源许可 / 商业授权

本仓库代码采用 [GNU Affero General Public License v3.0](LICENSE)（`AGPL-3.0-only`）开源。

- **开源使用**：允许学习、修改、部署和商业使用，但必须遵守 AGPL-3.0，包括保留版权与许可证声明、提供对应源码，以及在通过网络提供修改版服务时向用户提供对应源码。
- **商业授权**：如需闭源修改、专有 SaaS、私有化商业交付、品牌授权或免除 AGPL 的部分开源义务，请参阅 [商业授权说明](COMMERCIAL_LICENSE.md)。
- **参与贡献**：提交代码前请阅读 [贡献指南](CONTRIBUTING.md)、[行为准则](CODE_OF_CONDUCT.md) 与 [安全政策](SECURITY.md)。

## 📦 完整源码 / 技术支持

本仓库面向技术交流开放。**完整业务模块源码、数据库设计、部署与二次开发支持**，请通过以下方式联系：

- **微信：`GRXC2312`**（备注「GEO源码」）
- 或扫码添加：

<img src="static/qrcode.jpg" width="200" alt="扫码添加微信" />

**➡️ 完整源码 / 技术支持 / 定制开发 / 商业授权，欢迎联系 ⬅️**

---

## 📄 声明

> **作者声明：没有在任何其他平台进行代码售卖，请谨慎鉴别。因非官方渠道交易产生的纠纷与后果，项目维护者不承担责任。**
>
> 本项目可以依据 AGPL-3.0 进行使用、修改和商业部署，但使用者必须履行该许可证规定的版权保留、源码提供及网络服务开源义务。任何使用行为均不得违反适用法律法规。

- 「蓝鲸GEO」名称、Logo、商标及相关品牌权益不因源码开源而自动授权；
- 意境 AI 内置的案例、作品和算力示例不代表真实账户数据；
- 如需闭源或专有商业使用，请取得独立的[商业授权](COMMERCIAL_LICENSE.md)。
