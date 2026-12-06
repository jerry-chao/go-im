# go-im

以即时通讯为场景的 Go 服务端实践项目。客户端计划采用轻量 Vue，重点学习 Go 并发与网络编程、IM 消息投递、Coding Agent 协作、运行时 AI 诊断和 Kubernetes 发布。

**当前已实现最小在线单聊**：固定演示身份可以发送文本，在线参与者通过 WebSocket 接收消息，第三人不能发送或订阅。Vue、历史补拉、群聊、运行时诊断和部署仍在计划中。

- [完整实践路线图](ROADMAP.md)：各阶段的设计取舍、实现步骤与验收条件。
- [IM 术语表](GLOSSARY.md)：区分会话、连接、提交确认和投递尝试。
- [Coding Agent 工作流](docs/coding-agent-workflow.md)：项目 skill、任务交接和知识沉淀。

## 本地验证

在本仓根目录运行（需要 Go 1.26 或更新版本）：

```sh
go build ./...
go test ./...
go test -race ./...
go vet ./...
```

`-race` 需要启用 CGO 和与平台兼容的 C 编译器。独立 HTTP/WS 客户端的端到端用例可用 `go test ./internal/directchat -run '^TestOnlineDirectChat$' -count=20` 重跑。

### 启动本地单聊演示

```sh
go run ./cmd/imserver
```

服务仅监听 `127.0.0.1:8080`。先用支持自定义请求头的 WebSocket 客户端连 `ws://127.0.0.1:8080/conversations/alice-bob/events`，设置 `Authorization: Bearer demo-bob`。保持连接，在另一个终端发送：

```sh
curl -i http://127.0.0.1:8080/conversations/alice-bob/messages \
  -H 'Authorization: Bearer demo-alice' \
  -H 'Content-Type: application/json' \
  --data '{"text":"hello Bob"}'
```

HTTP 返回 `201` 和消息 ID；Bob 的连接应收到相同 ID。改用 `demo-carol` 发送或订阅均返回 `403`。这些 token 是固定公开演示值，不能用于正式部署；退出进程后内存消息丢失。详见[单聊验收契约](docs/direct-chat.md)。

## 目标场景

| 场景 | 访问边界 | 消息与投递目标 |
|---|---|---|
| 单聊 | 固定的两位参与者，只有参与者能读写 | 保存会话历史；在线投递，离线后按会话位置补拉 |
| 工作群 | 持久成员关系；发送和读取受群权限约束 | 复用单聊的历史与补拉机制；退群后可见范围在实现前确定 |
| 直播群 | 围绕一场直播的聊天室，按房间订阅；不涉及音视频 | 优先向在线订阅者广播；不承诺逐用户离线补投。将来如需短期回放，单独定义保留时长与容量上限 |

## 初始架构方向

先做**单 Go 模块、单进程、纯文本消息**。`cmd/imserver` 负责启动与停机，首条单聊链路在 `internal/directchat/`。连接和传输层不决定会话权限与历史策略；单聊和工作群共用持久消息路径，直播群使用在线广播策略，不为三个场景各搭一套服务。

首版计划用 HTTP 发送消息和补拉历史、用 WebSocket 推送；Vue 只做演示身份、会话切换、发收消息和连接状态。**服务端提交确认不等于接收方收到，更不等于已读。** 持久会话的推送用于加速展示，缺失消息靠补拉恢复；直播群优先向在线订阅者广播。

## 项目路线图

先建立 Coding Agent 工作流，再跑通消息投递；验证故障定位和发布以后，才让运行时 Agent 申请变更策略。完成标准以可重复执行的检查为准，详见 [ROADMAP.md](ROADMAP.md)。

| 阶段 | 要完成什么 | 过关标志 |
|---|---|---|
| P0 · Coding Agent 工作流 | 完整新功能、功能微调、缺陷修复三条流程；共用 Skill 入口、可续跑检查点、授权分工和外部实践登记 | 三条流程通过自检；首个真实任务能从检查点接续，并留下可复核证据 |
| M0 · 验收契约 | 定义参与者、术语、身份边界、正例和失败反例 | 能在不看代码的情况下判断未授权访问、重试、断线和慢连接的预期结果 |
| M1 · 内存单聊 | Go HTTP/WebSocket + Vue 双窗口；练习值与指针、接口、`context`、并发读写和 `-race` | Bob 实际收到 Alice 的消息，第三人无法访问；同进程内验证重试去重和断线补拉 |
| M2 · 持久消息与工作群 | PostgreSQL 事务、连接池、会话顺序、幂等及成员授权 | 重启后历史仍在；并发重试只落一条；数据库失败不返回提交成功，退出成员不能新读写 |
| M3 · 直播群与反压 | 房间订阅、在线广播、有界发送队列和基础限流；练习 goroutine 生命周期、benchmark、`pprof`、GMP 与 GC | 慢连接不拖住其他订阅者；房间不串流，有可复跑的性能基线 |
| M4 · 端到端定位 | 脚本化探测、结构化日志、指标与 OpenTelemetry tracing | 用一次失败探测定位到授权、存储、排队或推送；证据缺失时不猜测 |
| M5 · Kubernetes 发布 | 配置与密钥管理、跨 Pod 投递、滚动升级、定向灰度及回滚 | 两个独立 Pod 上的用户能通信；可演练配置生效、密钥轮换、重连补拉和灰度撤回 |
| M6 · 运行时 AI Agent | 用 Ontology 关联消息、连接、Pod、部署版本和证据；Hands 提供只读 MCP 工具，Brains 根据证据诊断 | 输出可核对的故障定位和依据；权限越界、证据缺失或过期时安全停止 |
| M7 · 限流自动化 | 在 staging 先生成并预演提案，再经人工批准进行小范围应用、观测和回滚 | 能重跑一场完整的调整演练；不合规建议被拒绝，首版不开放生产自动写入 |

**Coding Agent 实践贯穿各阶段**：用 DDD 术语与场景契约约束实现，以项目 Skill 固化验证步骤；仅在授权后将独立任务交给子 Agent，隔离开发 MCP 与运行时工具权限。临时假设和交接留在 Memory，经验证的规则沉淀为可复用的 Knowledge。见 [Coding Agent 工作流](docs/coding-agent-workflow.md)。

**开发入口：** 新 checkout 先运行 `bash scripts/init-skills.sh` 安装项目固定的 [通用与 Go Skills](docs/agent-skills.md)，再用 `/im-workflow` 选择完整新功能、功能微调或缺陷修复。用 `bash scripts/test-im-flow.sh` 自检阶段流转；外部实践的取舍和复查条件见[实践登记册](docs/practice-register.md)。

**下一步：继续 M1。** 最小在线单聊之后，补会话历史、断线恢复与幂等重试，再接轻量 Vue 客户端。

**最终验收**：三个可重复运行的演示，分别覆盖三种聊天场景、Kubernetes 发布与回滚、基于证据的诊断与获批后的限流调整。

## 参考来源

仅参考公开设计，不复制代码或引入这些项目作为运行依赖。

- [OpenIM Server](https://github.com/openimsdk/open-im-server) 的[消息校验源码](https://github.com/openimsdk/open-im-server/blob/main/internal/rpc/msg/verify.go)：区分单聊和群聊的发送校验。借鉴会话授权边界，不照搬多服务部署。
- [Tinode API](https://github.com/tinode/chat/blob/master/docs/API.md#how-it-works)：区分网络连接（session）、用户和会话主题（topic），并用统一的 topic 概念描述单聊和群聊。借鉴这一区分，不照搬客户端协议。
- [Centrifugo](https://github.com/centrifugal/centrifugo) 的[频道文档](https://centrifugal.dev/docs/server/channels)与[历史和恢复文档](https://centrifugal.dev/docs/server/history_and_recovery)：用频道订阅做实时广播，并将短期恢复与业务持久历史区分。作为直播群的设计参照，不预先引入代理或 Redis。
- [Go 官方模块布局](https://go.dev/doc/modules/layout)：服务入口可放在 `cmd/`，私有实现按需放入 `internal/`。
