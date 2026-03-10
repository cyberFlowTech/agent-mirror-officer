# OpenClaw 接入与项目整合方案

## 1. 文档目标

本文档用于说明如何在当前项目 `history-mirror-officer-agent` 中接入 OpenClaw 相关能力，使用户可以通过当前 Agent：

- 接入自己的账户
- 管理自己的账号
- 管理自己的群聊/部落/频道
- 执行动态发布、评论等操作
- 逐步扩展到自动发帖

本文档同时明确上级目录多个仓库在该方案中的职责边界，避免把整个平台服务实现直接耦合进当前 Agent 项目。

## 2. 当前项目定位

当前项目是一个轻量的 Go Agent 应用，不是整个平台的业务主服务。

从 [`go.mod`](/Users/leon/Documents/Project/GO/history-mirror-officer-agent/go.mod) 看，当前项目主要依赖：

- `zapry-agents-sdk-go`
- `go-openai`
- `sqlite`

因此，本项目适合承担以下职责：

- 用户入口
- Agent 编排
- 工具调用
- 轻量状态管理
- 自动化任务编排

本项目不适合直接承接：

- 完整 OAuth2 服务实现
- 账户系统主实现
- 群/部落/动态服务主实现
- 重型 go-zero 平台基础设施

结论：当前项目应作为 `Agent Gateway + Adapter + Orchestrator`，而不是重新实现整个 OpenClaw 平台后端。

## 3. 上级仓库职责划分

### 3.1 `rpclient`

仓库：[`../rpclient`](/Users/leon/Documents/Project/GO/rpclient)

用途：

- 提供 RPC/Proto 生成代码
- 提供 `authen`、`club`、`im`、`dynamic` 等服务的 client types
- 适合作为当前项目的协议依赖

建议：

- 直接作为当前项目依赖引入
- 在当前项目中封装为 adapter/client 层
- 不直接让 handler 调用 `rpclient`

结论：

- `rpclient` 是当前项目最适合直接整合的仓库

### 3.2 `zapry-authen`

仓库：[`../zapry-authen`](/Users/leon/Documents/Project/GO/zapry-authen)

用途：

- OAuth2 鉴权
- access token 校验
- 传统业务登录态管理
- `LoginAuto / GetLoginAutoInfo / CheckAuth`

关键结论：

- `OAuth2 token` 只解决“用户身份是谁”
- OpenClaw 业务接口仍然依赖 `user_id + sessid + sign + sign_time + uuid + api + version`

建议：

- 不把 `zapry-authen` 的服务实现复制进当前项目
- 当前项目只通过 client 调它的 RPC/API
- 把它视为“认证与 session bridge 服务”

### 3.3 `mimokit`

仓库：[`../mimokit`](/Users/leon/Documents/Project/GO/mimokit)

用途：

- 通用工具库
- 中间件、缓存、日志、若干公共能力

建议：

- 只借鉴实现思路
- 只在必要时复制小型纯工具函数
- 不建议整仓直接作为当前项目的重依赖

原因：

- 会引入大量基础设施依赖
- 会把当前轻量 Agent 项目拖成平台服务风格

### 3.4 `mimo-user / mimo-club / mimo-im / mimo-dynamicsrv`

这些仓库更偏业务服务实现，不适合作为当前项目的直接依赖。

建议用途：

- 阅读业务语义
- 验证字段和接口边界
- 参考服务端实现细节

不建议：

- 在当前项目里直接 import 这些仓库作为主依赖

结论：

- 当前项目应该依赖它们的“协议与能力边界”，而不是依赖它们的“完整服务实现”

## 4. OpenClaw 相关核心能力图

从现有 API 定义来看，本次接入主要围绕三类能力：

### 4.1 身份与会话

来源：

- [`../rpclient/api/authen.api`](/Users/leon/Documents/Project/GO/rpclient/api/authen.api)
- [`../zapry-authen`](/Users/leon/Documents/Project/GO/zapry-authen)

职责：

- OAuth2 token 校验
- 用户身份识别
- 生成/恢复业务会话 `sessid`

### 4.2 群/部落/频道管理

来源：

- [`../rpclient/api/club.v1.api`](/Users/leon/Documents/Project/GO/rpclient/api/club.v1.api)
- [`../rpclient/api/im.v1.api`](/Users/leon/Documents/Project/GO/rpclient/api/im.v1.api)

职责：

- 列出用户的部落/群聊/频道
- 获取群详情、成员、权限
- 公告、禁言、踢人等群管理

### 4.3 动态/发帖

来源：

- [`../rpclient/api/dynamic.api`](/Users/leon/Documents/Project/GO/rpclient/api/dynamic.api)

职责：

- 发布动态
- 删除动态
- 评论
- 点赞
- 获取动态列表和详情

## 5. 核心技术判断

### 5.1 `AuthJwt` 不是业务调用态

从 [`../mimokit/auth/v2/auth.go`](/Users/leon/Documents/Project/GO/mimokit/auth/v2/auth.go) 和 [`../zapry-authen/v1/rpc/internal/logic/oauth2CheckLogic.go`](/Users/leon/Documents/Project/GO/zapry-authen/v1/rpc/internal/logic/oauth2CheckLogic.go) 可知：

- `AuthJwt` / `Oauth2Check` 返回的是 OAuth2 身份
- 它只能说明“请求者是谁”
- 它不能直接用于调用 `club/im/dynamic` 业务 API

### 5.2 真正业务调用还需要 SessionContext

当前业务接口统一依赖 `CommonReq/CommonParams`，通常包含：

- `user_id`
- `sessid`
- `api`
- `version`
- `version_code`
- `uuid`
- `lan`
- `sign`
- `sign_time`

因此，当前项目必须先建立统一的业务调用上下文。

建议定义：

```go
type SessionContext struct {
    UserID      int64
    SessID      string
    UUID        string
    API         string
    Version     string
    VersionCode string
    Lan         string
    Sign        string
    SignTime    int64
}
```

### 5.3 必须做一层 Session Bridge

目标链路：

`OAuth2 access token -> Oauth2Check -> uid -> LoginAuto -> sessid -> 生成签名 -> 调业务服务`

这层桥接是整个接入的第一优先级。  
如果没有它，后续群管理和发帖都不稳定。

## 6. 推荐整合架构

建议在当前项目新增如下分层。

### 6.1 integrations 层

职责：封装对外部服务的调用。

建议目录：

- `internal/integrations/authen`
- `internal/integrations/openclaw`

建议文件：

- `internal/integrations/authen/client.go`
- `internal/integrations/openclaw/client.go`
- `internal/integrations/openclaw/club_client.go`
- `internal/integrations/openclaw/im_client.go`
- `internal/integrations/openclaw/dynamic_client.go`

### 6.2 services/openclaw 层

职责：面向业务场景编排外部能力。

建议目录：

- `internal/services/openclaw`

建议文件：

- `session_bridge.go`
- `signer.go`
- `account_manager.go`
- `group_manager.go`
- `dynamic_manager.go`
- `automation_manager.go`

### 6.3 handlers 层

职责：承接用户指令，调用 service，不直接触达外部协议 client。

建议文件：

- `internal/handlers/openclaw.go`

建议命令：

- `/oc_me`
- `/oc_groups`
- `/oc_post`
- `/oc_jobs`

### 6.4 agent tools 层

职责：把 OpenClaw 能力变成 Agent 可调用工具。

当前可扩展点：

- [`internal/services/chat/agent_tools.go`](/Users/leon/Documents/Project/GO/history-mirror-officer-agent/internal/services/chat/agent_tools.go)

建议后续新增工具：

- `openclaw_get_profile`
- `openclaw_list_groups`
- `openclaw_create_post_draft`
- `openclaw_publish_post`
- `openclaw_list_scheduled_posts`

## 7. 推荐目录改造方案

建议新增目录结构如下：

```text
internal/
  integrations/
    authen/
      client.go
    openclaw/
      client.go
      club_client.go
      dynamic_client.go
      im_client.go
  services/
    openclaw/
      session_bridge.go
      signer.go
      account_manager.go
      group_manager.go
      dynamic_manager.go
      automation_manager.go
  handlers/
    openclaw.go
```

如果后续需要落库存储连接态、任务状态和执行日志，可继续补：

```text
internal/
  repository/
    sqlite/
      openclaw_account_repo.go
      openclaw_job_repo.go
      openclaw_action_log_repo.go
```

## 8. 数据模型建议

当前项目已有 `sqlite`，适合先做第一版轻量存储。

建议新增以下表。

### 8.1 `openclaw_accounts`

用途：

- 存储用户绑定的 OpenClaw 连接态

建议字段：

- `id`
- `local_user_id`
- `provider`
- `oauth_sub`
- `oauth_uid`
- `openclaw_user_id`
- `sessid`
- `uuid`
- `api`
- `version`
- `version_code`
- `lan`
- `status`
- `last_login_auto_at`
- `last_sync_at`
- `created_at`
- `updated_at`

说明：

- `sessid` 建议不要长期明文存储
- 若会话可重签，优先存“可重建上下文”，不要只存一次性会话

### 8.2 `openclaw_groups`

用途：

- 缓存用户可管理的部落/群/频道

建议字段：

- `id`
- `account_id`
- `group_type`
- `group_id`
- `map_id`
- `tb_mid`
- `name`
- `role`
- `permissions_json`
- `last_sync_at`

### 8.3 `openclaw_post_jobs`

用途：

- 管理发帖任务

建议字段：

- `id`
- `account_id`
- `group_id`
- `mode`
- `title`
- `content`
- `media_json`
- `status`
- `scheduled_at`
- `published_at`
- `error_message`
- `created_at`
- `updated_at`

### 8.4 `openclaw_action_logs`

用途：

- 审计所有外部执行动作

建议字段：

- `id`
- `account_id`
- `action`
- `target_type`
- `target_id`
- `request_payload`
- `result_payload`
- `status`
- `error_message`
- `created_at`

## 9. 第一版功能范围

第一版不要一开始就做“全自动发帖”，建议先打最小闭环。

### P0 能力

- 用户完成 OAuth2 身份校验
- 系统桥接出 OpenClaw 业务 session
- 用户查看自己的账号信息
- 用户查看自己可管理的群/部落
- 用户手动发一条测试动态

### P1 能力

- 创建动态草稿
- 定时发布
- 查看发布记录
- 简单失败重试

### P2 能力

- Agent 自动生成发布内容
- 自动化规则执行
- 群管理动作二次确认

## 10. 推荐实施顺序

### 阶段 1：协议接入

目标：

- 引入 `rpclient`
- 能在当前项目中调用 `authen / club / im / dynamic` client

交付：

- `integrations` 初版

### 阶段 2：会话桥接

目标：

- 从 OAuth2 token 拿到 `uid`
- 用 `LoginAuto` 换出 `sessid`
- 统一生成 `SessionContext`

交付：

- `session_bridge.go`
- `signer.go`

### 阶段 3：群和动态能力打通

目标：

- 获取用户可管理的群/部落
- 获取群详情
- 发布测试动态

交付：

- `group_manager.go`
- `dynamic_manager.go`
- `/oc_me`
- `/oc_groups`
- `/oc_post`

### 阶段 4：自动化

目标：

- 任务入库
- 到点执行
- 错误重试
- 执行日志

交付：

- `automation_manager.go`
- 调度任务

### 阶段 5：Agent 工具化

目标：

- 用户自然语言触发 OpenClaw 工具
- AI 生成草稿
- 用户确认后执行

交付：

- `agent_tools.go` 扩展

## 11. 最小可交付接口建议

建议第一批只做以下接口或命令：

- `/oc_me`
  查看当前绑定状态和用户信息
- `/oc_groups`
  查看可管理群/部落
- `/oc_post <group> <content>`
  在指定群/部落发测试动态
- `/oc_jobs`
  查看自动发帖任务

这比一开始就支持大量管理动作更稳。

## 12. 风险与控制点

### 12.1 风险：OAuth2 和业务 session 混淆

问题：

- OAuth2 token 不等于业务调用态

控制：

- 强制通过 `SessionBridge` 统一换出调用态

### 12.2 风险：高风险动作无审计

问题：

- 自动发帖、群管理、禁言、踢人都属于高风险外部动作

控制：

- 所有写操作写入 `openclaw_action_logs`
- 高风险动作必须支持人工确认

### 12.3 风险：handler 直接耦合外部接口

问题：

- 后期难维护，难测试

控制：

- handler 只调 service
- integrations 只负责协议转换

### 12.4 风险：一开始目标过大

问题：

- “账号管理 + 群管理 + 自动发帖 + Agent 自动化”一次做完，必然失控

控制：

- 先做最小闭环
- 按 `P0 -> P1 -> P2` 演进

## 13. 推荐下一步

下一步建议直接开始做以下产物：

1. 在当前项目引入 `rpclient`
2. 设计 `SessionContext`
3. 实现 `session_bridge.go`
4. 设计 sqlite 表结构
5. 先打通 `/oc_me`、`/oc_groups`、`/oc_post`

## 14. 总结

本项目整合 OpenClaw 的正确方式不是把上级所有仓库并入当前仓库，而是：

- 把 `rpclient` 作为协议依赖
- 把 `zapry-authen` 作为认证和 session bridge 服务
- 把 `mimokit` 作为参考工具库
- 把 `mimo-*` 仓库作为业务语义参考
- 在当前项目内新增 `integrations + services/openclaw + handlers` 三层

最终目标是让当前项目成为一个：

- 轻量 Agent 入口
- 稳定的 OpenClaw 适配层
- 可审计的自动化执行器

而不是变成平台主服务本身。
