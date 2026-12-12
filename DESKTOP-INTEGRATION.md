# 桌面端对接说明

蓝鲸GEO 的桌面端（Windows / macOS）负责：设备注册与在线保活、AI 平台窗口管理（独立浏览器指纹与代理）、执行诊断采集任务、承载远程桌面控制。**桌面端项目本身未随本仓库开源**，但后端与桌面端交互的全部接口都已提供，你可以自行实现桌面端，也可以让 AI 依据本文档协助开发。

- 所有接口经由网关访问，默认 `http://<后端主机>:9191`，路径前缀 `/online`（本地开发经前端代理为 `/api/online/...`）。
- 响应为统一 JSON 结构：`{"code": 200, "msg": "...", "result": ...}`，`code != 200` 视为失败。
- 生产环境请使用 HTTPS / WSS，并为 WebRTC 配置 STUN/TURN。

## 1. 设备管理接口（REST）

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| POST | `/online/device` | 创建设备（管理端调用） |
| GET | `/online/device/list` | 设备列表 |
| GET | `/online/device/:id` | 设备详情 |
| PUT | `/online/device/:id` | 更新设备 |
| DELETE | `/online/device/:id` | 删除设备 |
| PUT | `/online/device/:id/bind` | 绑定设备（得到 `device_code`） |
| PUT | `/online/device/:id/unbind` | 解绑设备 |
| DELETE | `/online/device/:id/window/:window_id` | 删除某个 AI 窗口 |
| GET | `/online/device/ai-window-count?device_code=` | 查询设备的 AI 窗口数量 |

以下接口要求设备 WebSocket 已在线，并携带 `device_code`（路径或查询参数）：

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/online/device/window-list?device_code=` | 设备上报当前 AI 平台窗口列表 |
| POST | `/online/device/:device_code/window` | 在设备上创建 AI 平台窗口 |
| GET | `/online/device/window-detail?device_code=` | 查询窗口详情（指纹、代理等） |
| PUT | `/online/device/window-special-diagnosis` | 设置窗口的专项诊断平台 |
| PUT | `/online/device/window-proxy` | 设置窗口代理 |
| PUT | `/online/device/window-restart` | 重启指定窗口 |
| GET | `/online/device/window-data?device_code=` | 读取窗口运行数据 |
| PUT | `/online/device/app-restart` | 重启桌面端应用 |

## 2. 设备 WebSocket 接入

```
GET /online/common/ws/device/connect?device_code=<设备码>&machine_code=<机器码>
```

- `device_code`、`machine_code` 均必填；握手成功即视为设备在线。
- 服务端每 50 秒发送 WebSocket Ping，桌面端必须回 Pong，超时未回应会被判定离线。

### 消息格式

双向消息统一为 `{"action": "...", "data": {...}}`。

**服务端 → 桌面端**（按 `action` 分发）：

| action | 说明 |
| --- | --- |
| `run_ai_diagnosis` | 执行普通 AI 诊断任务，在对应平台窗口采集回答 |
| `get_new_diagnosis_task_id` | 领取新任务标识 |
| `close_ai_diagnosis` | 停止指定任务 |
| `run_special_diagnosis` | 执行专项诊断采集（含超时时长） |
| `get_window_list` | 要求返回当前窗口列表 |
| `remote_start` / `remote_signal` / `remote_lease` / `remote_stop` | 远程控制指令与 WebRTC 信令，`data` 内含 `connection_id` |

**桌面端 → 服务端**：

```json
// 诊断任务回调：采集结果进入消息队列，由 geo 服务生成报告
{"action": "ai_diagnosis_accept", "data": {
  "task_id": 123,
  "type": "init",        // init=任务初始化通知；result=平台结果
  "name": "deepseek",   // 平台名
  "finish": false,       // true 表示该平台完成
  "data": "..."          // 结果 JSON 字符串
}}

// 远程控制信令回传（answer / ice）
{"action": "remote_signal", "data": {"type": "answer", "sdp": "..."}}
```

## 3. 诊断任务链路

```
用户提交诊断(前端) → geo 服务 → online 服务(NotifyDevice) → 桌面端 WS 下发 run_ai_diagnosis
桌面端在各 AI 平台窗口执行采集 → ai_diagnosis_accept 逐平台回报 → RabbitMQ → geo 服务生成报告
```

桌面端只需实现：接收任务 → 打开/复用对应平台窗口 → 采集回答 → 按 `ai_diagnosis_accept` 格式回报进度与结果。

## 4. 远程桌面控制（WebRTC）

1. 控制端（浏览器）`POST /online/remote/session`，请求体 `{"device_id": 1}`，创建远控会话。
2. 控制端连接 `GET /online/common/ws/remote/connect`，通过会话接入。
3. 信令方向固定：**控制端发 offer，桌面端发 answer**，双方互发 `ice` 候选；桌面端经 `remote_signal` 上报。
4. 会话由 `remote_lease` 续期；任一端断开或 `DELETE /online/remote/session/:id` 后结束，桌面端收到 `remote_stop`。
5. 跨网络 NAT 穿透需自行部署 STUN/TURN，并在桌面端与浏览器侧配置。

## 5. AI 平台与模型接入

- 桌面端为每个 AI 平台维护独立浏览器窗口：独立指纹、独立代理，窗口的创建、代理、重启均由第 1 节接口管理。
- 服务端生成类能力（诊断分析、文章创作、建站优化等）通过 etcd `global.json` 的 `ai_config` 调用模型服务，支持接入 OpenAI 兼容接口；与桌面端采集互不冲突：**桌面端负责在真实 AI 平台采集回答，`ai_config` 负责分析生成**。

## 6. 内部 RPC（供理解链路，桌面端无需实现）

`online` 服务对内提供 gRPC：`GetIdleDevice`（获取空闲设备）、`SendDeviceRequest`（同步请求-响应，带超时）、`NotifyDevice`（异步通知）。桌面端只需要实现上述 WebSocket 协议即可。

## 7. 安全建议

- 生产环境全链路 HTTPS / WSS，网关开启 IP 校验与限流。
- `machine_code` 与设备绑定关系应做校验，防止设备码被冒用。
- 远程控制会话应校验发起人权限（服务端已做会话鉴权），桌面端不要再向第三方暴露本地控制端口。
