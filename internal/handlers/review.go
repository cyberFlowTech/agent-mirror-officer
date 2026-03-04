package handlers

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"history-mirror-officer-go/internal/repository/sqlite"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

// ReviewCommand 处理 /review <id> 达标|未达标|止损 [备注]。
func ReviewCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/review")

	raw := strings.TrimSpace(u.Message.Text)
	args := strings.Fields(strings.TrimSpace(strings.TrimPrefix(raw, "/review")))
	if len(args) < 2 {
		safeSend(bot, u.Message.Chat.ID, "用法：/review <记录ID> 达标|未达标|止损 [备注]\n例如：/review 12 达标 指标超出阈值")
		return
	}

	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil || id <= 0 {
		safeSend(bot, u.Message.Chat.ID, "记录ID格式不正确，请输入正整数。")
		return
	}

	result := strings.TrimSpace(args[1])
	status, label := mapReviewResult(result)
	if status == "" {
		safeSend(bot, u.Message.Chat.ID, "复盘结果只支持：达标 / 未达标 / 止损")
		return
	}

	note := ""
	if len(args) > 2 {
		note = strings.TrimSpace(strings.Join(args[2:], " "))
	}
	outcome := label
	if note != "" {
		outcome = fmt.Sprintf("%s：%s", label, note)
	}

	repo := sqlite.NewDecisionJournalRepo(nil)
	if err := repo.MarkOutcome(id, status, outcome); err != nil {
		log.Printf("[Review] 更新复盘结果失败 id=%d: %v", id, err)
		safeSend(bot, u.Message.Chat.ID, "更新复盘结果失败，请稍后再试。")
		return
	}

	safeSend(bot, u.Message.Chat.ID, fmt.Sprintf("已记录复盘结果：#%d %s", id, outcome))
}

func mapReviewResult(input string) (status string, label string) {
	switch strings.TrimSpace(input) {
	case "达标", "done":
		return "done", "达标"
	case "未达标", "failed":
		return "failed", "未达标"
	case "止损", "stopped":
		return "stopped", "止损"
	default:
		return "", ""
	}
}

