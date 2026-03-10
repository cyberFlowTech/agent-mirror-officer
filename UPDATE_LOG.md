# 更新记录（Update Log）

用于记录本项目的持续更新。每次改动请写入对应栏目，避免信息散落。

## 记录规则
- 每次提交后追加一条记录（按日期倒序）。
- 记录格式：`日期 | Commit | 变更摘要 | 影响文件`
- 技能、提示词相关改动优先写到“技能与提示词更新”栏目。
- 数据库结构变更必须写到“数据与存储更新”栏目。

---

## 技能与提示词更新

- 2026-03-10 | `uncommitted` | 添加 OpenClaw 集成骨架：integrations 层（authen/openclaw client 接口）、services/openclaw 层（session_bridge、signer、group/dynamic/automation manager）、handler 占位入口，以及接入方案文档 | `internal/integrations/authen/client.go`, `internal/integrations/openclaw/client.go`, `internal/services/openclaw/session_bridge.go`, `internal/services/openclaw/signer.go`, `internal/services/openclaw/group_manager.go`, `internal/services/openclaw/dynamic_manager.go`, `internal/services/openclaw/automation_manager.go`, `internal/handlers/openclaw.go`, `docs/openclaw-integration-plan.md`
- 2026-03-05 | `f7d4721` | SDK IsCommand/Command 支持 CaptionEntities，修复图片+caption命令不识别 | `zapry-agents-sdk-go/channel/zapry/types.go`
- 2026-03-05 | `f7d4721` | SDK Router 新增文本回退命令匹配（step 1b），兼容 Zapry 平台不发 entities 的场景 | `zapry-agents-sdk-go/channel/zapry/router.go`
- 2026-03-05 | `f7d4721` | 新增 `/photo_url` 命令，通过图片链接分析照片，绕开群聊媒体投递限制 | `internal/handlers/photo.go`, `internal/app/bootstrap.go`, `internal/handlers/command.go`
- 2026-03-05 | `f7d4721` | 新增 `ZAPRY_RAW_UPDATE_LOG` 环境变量，支持原始 JSON 诊断日志 | `zapry-agents-sdk-go/channel/zapry/api.go`
- 2026-03-05 | `f7d4721` | README 同步更新摄影命令触发方式说明 | `README.md`
- 2026-03-05 | `uncommitted` | 多 skill 路由规范落地：意图路由升级为 `history-mirror + photo-analysis + chat`，加入优先级冲突规则（`photoplan > photoparams > photo > roast > duel > mirror`）并接入 chat 分发 | `internal/services/intent/router.go`, `internal/handlers/chat.go`, `internal/services/intent/router_test.go`
- 2026-03-05 | `uncommitted` | 扩展摄影能力命令：新增 `/photoplan`（拍摄计划）与 `/photoparams`（参数建议），并同步菜单、帮助文案与 SOUL 命令契约 | `internal/handlers/photo.go`, `internal/app/bootstrap.go`, `internal/handlers/command.go`, `SOUL.md`
- 2026-03-05 | `uncommitted` | 落地摄影入口：新增 `/photo` 命令与图片消息 caption 分析链路，并接入命令菜单与帮助文案 | `internal/handlers/photo.go`, `internal/handlers/chat.go`, `internal/app/bootstrap.go`, `internal/handlers/command.go`
- 2026-03-05 | `uncommitted` | 新增第二个 agent 骨架 `photo-mirror-officer`：独立 SOUL + skills，并支持通过环境变量切换 profile 加载 | `internal/app/bootstrap.go`, `cmd/photo-mirror-officer/main.go`, `agents/photo-mirror-officer/SOUL.md`, `agents/photo-mirror-officer/skills/photo-analysis/SKILL.md`, `agents/photo-mirror-officer/skills/history-mirror/SKILL.md`
- 2026-03-05 | `uncommitted` | 命令菜单注册增强：全量命令 3 次重试，失败自动降级核心命令集，避免客户端菜单空白 | `internal/app/bootstrap.go`
- 2026-03-05 | `uncommitted` | 统一命令响应口吻：移除“好玩但有用”等娱乐化描述，改为人设化决策文案 | `internal/handlers/command.go`, `internal/handlers/fun.go`
- 2026-03-05 | `uncommitted` | MBTI 改为全局固定人格模式：统一 MBTI=INTJ，不再按用户单独设置；命令与话术同步调整 | `internal/handlers/mbti.go`, `internal/services/runtime.go`, `internal/services/memory/user_memory.go`, `internal/handlers/command.go`, `internal/app/bootstrap.go`, `SOUL.md`
- 2026-03-05 | `uncommitted` | 新增 MBTI 能力：支持 `/mbti` 查看/设置、自然语言识别 MBTI 问答，并按 MBTI 注入话术风格 | `internal/handlers/mbti.go`, `internal/handlers/chat.go`, `internal/app/bootstrap.go`, `internal/handlers/command.go`, `internal/services/memory/user_memory.go`, `internal/services/runtime.go`, `SOUL.md`, `prompts/elena_character.txt`
- 2026-03-05 | `uncommitted` | 命令改造为无空格形式：新增 `/duel`、`/roast` 及一组独立互动命令，并同步 SOUL/技能/提示词映射 | `internal/app/bootstrap.go`, `internal/handlers/tarot.go`, `internal/handlers/fun.go`, `internal/handlers/command.go`, `SOUL.md`, `skills/history-mirror/SKILL.md`, `prompts/history_mirror_v2_template.md`
- 2026-03-05 | `uncommitted` | 新增可复用摄影分析技能 `photo-analysis`，用于“拍照-分析技巧-给建议”场景 | `skills/photo-analysis/SKILL.md`
- 2026-03-04 | `uncommitted` | 统一润色 SOUL 与提示词文案：对齐命令契约、V2 必填项和风格约束 | `SOUL.md`, `prompts/elena_character.txt`, `prompts/history_mirror_v2_template.md`
- 2026-03-04 | `uncommitted` | 重构 SOUL 人设：能力边界、命令契约、互动玩法与 V2 输出模板统一 | `SOUL.md`
- 2026-03-04 | `uncommitted` | 扩展 `/play` 新模式：`radar/tempo/wager/easter`，并支持节奏建议与赔率声明快速输出 | `internal/handlers/fun.go`, `internal/handlers/command.go`
- 2026-03-04 | `uncommitted` | 增加镜像 V2 契约守卫：缺失反例/概率区间/假设卡/MVA 时自动补全重写一次 | `internal/handlers/mirror_contract.go`, `internal/handlers/chat.go`
- 2026-03-04 | `uncommitted` | 新增 `/review` 复盘结果回写命令，支持 达标/未达标/止损 | `internal/handlers/review.go`, `internal/handlers/command.go`, `internal/app/bootstrap.go`
- 2026-03-04 | `uncommitted` | `/mirror` 链路升级为 V2 执行入口，支持 `duel/roast` 模式解析，并在回复后自动写入决策日志 | `internal/handlers/tarot.go`, `internal/handlers/chat.go`
- 2026-03-04 | `8a5b3f4` | 升级历史镜像技能到 V2（新增反例、概率、可验证假设、duel/roast 模式）并新增 V2 提示词模板 | `skills/history-mirror/SKILL.md`, `prompts/history_mirror_v2_template.md`

## 数据与存储更新

- 2026-03-04 | `uncommitted` | 新增复盘调度器，按到期记录自动发起复盘提醒并转为 `review_requested` 状态 | `internal/services/review/scheduler.go`, `internal/repository/sqlite/decision_journal_repo.go`, `internal/app/bootstrap.go`
- 2026-03-04 | `uncommitted` | 新增 `decision_journal` Repository 并将 `decision_journal` 接入运行时建表 SQL（database.go） | `internal/repository/sqlite/decision_journal_repo.go`, `internal/repository/sqlite/database.go`
- 2026-03-04 | `8a5b3f4` | 新增 `decision_journal` 决策日志表，并接入 SQLite 建表脚本 | `internal/repository/sqlite/decision_journal.sql`, `internal/repository/sqlite/schema.go`

## 测试与质量更新

- 2026-03-04 | `uncommitted` | 新增镜像 V2 契约测试，覆盖必填项校验与补全指令构建 | `internal/handlers/mirror_contract_test.go`

## 工程化与发布更新

- 2026-03-04 | `ef6b1a8` | 新增 `.gitignore`、`Makefile`、GitHub Actions CI，并补充 README 开发命令 | `.gitignore`, `Makefile`, `.github/workflows/ci.yml`, `README.md`
- 2026-03-04 | `94fd329` | 忽略测试密钥文件，防止误提交 | `.gitignore`

---

## 条目模板（复制使用）

```text
- YYYY-MM-DD | `commit_hash` | 变更摘要 | `file1`, `file2`
```
