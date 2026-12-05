# go-im

基于 Go 的即时通讯后端。**当前仅初始化：命令打印状态后退出，不监听端口，不处理消息。** 不需要数据库、消息队列、容器或第三方 Go 依赖。

## 本地验证

在本仓根目录运行（需要 Go 1.26 或更新版本）：

```sh
go run ./cmd/imserver
go build ./...
go test ./...
go vet ./...
```

首条命令应输出 `go-im: scaffold only; no server started`。当前没有业务测试。`go.mod` 的 `example.com/go-im` 是本地占位名；确定独立仓的远端后，再改为实际模块路径。

## 目标场景（尚未实现）

| 场景 | 访问边界 | 消息与投递目标 |
|---|---|---|
| 单聊 | 固定的两位参与者，只有参与者能读写 | 保存会话历史；在线投递，离线后按会话位置补拉 |
| 工作群 | 持久成员关系；发送和读取受群权限约束 | 复用单聊的历史与补拉机制；退群后可见范围在实现前确定 |
| 直播群 | 围绕一场直播的聊天室，按房间订阅；不涉及音视频 | 优先向在线订阅者广播；不承诺逐用户离线补投。将来如需短期回放，单独定义保留时长与容量上限 |

## 初始架构方向

先做**单 Go 模块、单进程、纯文本消息**。`cmd/imserver` 只负责进程入口；等首条业务链路落地，再把私有代码放入 `internal/`。连接和传输层不决定会话权限与历史策略；单聊和工作群共用持久消息路径，直播群使用在线广播策略，不为三个场景各搭一套服务。

下一阶段先验证单聊端到端：授权发送 → 写入会话历史 → 在线收取 / 断线补拉。工作群随后复用同一条链路，增加成员授权；最后验证直播群订阅和广播，给慢连接设置有界队列，避免一个客户端拖住整个房间。传输协议、存储选型和部署设施按实际需求引入，本次不创建空包、不冻结 API，也不添加占位依赖。

## 参考来源

仅参考公开设计，不复制代码或引入这些项目作为运行依赖。

- [OpenIM Server](https://github.com/openimsdk/open-im-server) 的[消息校验源码](https://github.com/openimsdk/open-im-server/blob/main/internal/rpc/msg/verify.go)：区分单聊和群聊的发送校验。借鉴会话授权边界，不照搬多服务部署。
- [Tinode API](https://github.com/tinode/chat/blob/master/docs/API.md#how-it-works)：区分网络连接（session）、用户和会话主题（topic），并用统一的 topic 概念描述单聊和群聊。借鉴这一区分，不照搬客户端协议。
- [Centrifugo](https://github.com/centrifugal/centrifugo) 的[频道文档](https://centrifugal.dev/docs/server/channels)与[历史和恢复文档](https://centrifugal.dev/docs/server/history_and_recovery)：用频道订阅做实时广播，并将短期恢复与业务持久历史区分。作为直播群的设计参照，不预先引入代理或 Redis。
- [Go 官方模块布局](https://go.dev/doc/modules/layout)：服务入口可放在 `cmd/`，私有实现按需放入 `internal/`。
