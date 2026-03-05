# 历史镜像官 Agent（History Mirror Officer）

这是一个可直接运行的独立 Agent 项目，面向群聊决策场景，核心能力是把当前问题映射到历史相似事件，并输出简洁四段式建议。

## 快速启动

```bash
cd /Users/leon/Documents/Project/GO/history-mirror-officer-agent
# 方式1：直接使用已生成的 .env（推荐）
# 编辑 .env，填好 ZAPRY_BOT_TOKEN_TEST 和 OPENAI_API_KEY

# 方式2：按模板生成
# cp .env.test.example .env      # 测试环境
# cp .env.formal.example .env    # 正式环境

go run ./cmd/history-mirror-officer
```

或使用 Makefile：

```bash
make setup
make run
```

## 目录结构

- `SOUL.md`：Agent 人设与行为边界
- `skills/history-mirror/SKILL.md`：历史镜像分析技能定义
- `.env.test.example`：测试环境模板（polling）
- `.env.formal.example`：正式环境模板（webhook）
- `.env.example`：完整变量参考

## 开发命令

```bash
make test   # 运行单元测试
make vet    # 运行 go vet
make check  # test + vet
```

## 核心能力

- 历史类比生成：从当前议题抽取变量并匹配历史案例
- 四段式输出：历史案例摘要 + 成败关键因素 + 可迁移原则 + 风险预警
- 战略镜像分析：识别当前路径中的相似风险与拐点
- 群聊触发机制：支持 @ 触发与关键词触发
- 简洁输出模式：默认一屏内高价值判断

## 推荐触发方式

- 命令触发：`/mirror [议题]`
- 摄影分析：`/photo [场景说明]`（私聊可直接发图）
- 通过链接分析照片：`/photo_url <图片链接> [场景说明]`（群聊推荐，绕开平台媒体投递限制）
- 拍摄计划：`/photoplan [拍摄目标]`
- 参数建议：`/photoparams [场景说明]`
- 群聊触发：`@历史镜像官` 或出现高信号关键词（如"复盘/拐点/窗口期/赌注"）

## 示例输入

- "我们要不要在 6 个月内从工具产品转平台？团队只有 8 人，现金流紧张。"

## 示例输出骨架

1. 历史案例摘要：
2. 成败关键因素：
3. 可迁移原则：
4. 风险预警：
- 建议下一步（MVA）：
- 类比置信度：
