package handlers

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"time"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
	"history-mirror-officer-go/internal/services/memory"
)

var mbtiPattern = regexp.MustCompile(`(?i)(INFJ|INFP|INTJ|INTP|ISFJ|ISFP|ISTJ|ISTP|ENFJ|ENFP|ENTJ|ENTP|ESFJ|ESFP|ESTJ|ESTP)`)

var mbtiRand = rand.New(rand.NewSource(time.Now().UnixNano()))

// MBTICommand 处理 /mbti [类型] 命令。
func MBTICommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/mbti")
	raw := strings.TrimSpace(u.Message.Text)
	arg := strings.TrimSpace(strings.TrimPrefix(raw, "/mbti"))
	defaultMBTI := memory.DefaultPersonaMBTI()
	if arg == "" {
		safeSend(bot, u.Message.Chat.ID, buildMBTIReply("query", defaultMBTI))
		return
	}
	safeSend(bot, u.Message.Chat.ID, buildMBTIReply("set", defaultMBTI))
}

func handleMBTIInline(bot *agentsdk.AgentAPI, u agentsdk.Update, input string) bool {
	if u.Message == nil || u.Message.Chat == nil {
		return false
	}
	text := strings.TrimSpace(input)
	if text == "" {
		return false
	}
	defaultMBTI := memory.DefaultPersonaMBTI()
	if mbti := normalizeMBTI(text); mbti != "" && isMBTISetIntent(text) {
		safeSend(bot, u.Message.Chat.ID, buildMBTIReply("set", defaultMBTI))
		return true
	}

	if isMBTIQueryIntent(text) {
		safeSend(bot, u.Message.Chat.ID, buildMBTIReply("query", defaultMBTI))
		return true
	}
	return false
}

func buildMBTIReply(kind, mbti string) string {
	style := mbtiStyleShort(mbti)
	var candidates []string
	switch kind {
	case "set":
		candidates = []string{
			fmt.Sprintf("收到，我会按 %s 这条线来：%s。", mbti, style),
			fmt.Sprintf("OK，保持 %s 风格输出：%s。", mbti, style),
			fmt.Sprintf("明白，我就走 %s 这套话术：%s。", mbti, style),
		}
	default:
		candidates = []string{
			fmt.Sprintf("我是 %s 风格：%s。", mbti, style),
			fmt.Sprintf("当前按 %s 这个人格在回复你：%s。", mbti, style),
			fmt.Sprintf("我的默认路线是 %s：%s。", mbti, style),
		}
	}
	return candidates[mbtiRand.Intn(len(candidates))]
}

func mbtiStyleShort(mbti string) string {
	switch strings.ToUpper(strings.TrimSpace(mbti)) {
	case "INTJ":
		return "先结论后推理，重结构和取舍，建议可直接执行"
	case "ENTJ":
		return "目标导向，强调推进节奏和决策闭环"
	case "INTP":
		return "逻辑拆解优先，先澄清假设再给结论"
	case "ENTP":
		return "多方案对照，强调可逆性和试错效率"
	case "INFJ", "INFP", "ENFJ", "ENFP":
		return "先理解动机与感受，再给清晰行动建议"
	default:
		return "先判断风险，再给明确下一步动作"
	}
}

func normalizeMBTI(text string) string {
	m := mbtiPattern.FindString(strings.ToUpper(strings.TrimSpace(text)))
	return strings.ToUpper(strings.TrimSpace(m))
}

func isMBTISetIntent(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	return strings.Contains(lower, "我是") ||
		strings.Contains(lower, "我的mbti") ||
		strings.HasPrefix(lower, "mbti是") ||
		strings.HasPrefix(lower, "mbti ")
}

func isMBTIQueryIntent(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	if !strings.Contains(lower, "mbti") {
		return false
	}
	return strings.Contains(lower, "我") ||
		strings.Contains(lower, "我的") ||
		strings.Contains(lower, "是什么") ||
		strings.Contains(lower, "是啥")
}
