package intent

import (
	"log"
	"regexp"
	"strings"

	"history-mirror-officer-go/internal/domain"
)

var (
	// 仅支持 /mirror
	mirrorCmdPattern = regexp.MustCompile(`(?i)^/mirror\s*(.*)$`)
	helpPattern    = regexp.MustCompile(`(?i)^(help|/help|帮助|怎么用|能做什么|功能|指令|命令)`)
	introPattern   = regexp.MustCompile(`(?i)^(intro|/intro|你是谁|你是做什么的|自我介绍|介绍下你自己)`)
	greetPattern   = regexp.MustCompile(`(?i)^(你好|嗨|哈喽|在吗|hi|hello)[\s!！,.。~]*$`)
	mirrorKeywordPattern = regexp.MustCompile(`(?i)(历史|镜像|复盘|战略|路线|拐点|对标|以史为鉴|失败教训|窗口期|组织惯性|风险预警|可迁移原则)`)
)

// Router 单技能意图路由：/mirror 或战略类关键词时走 mirror，其余走聊天。
type Router struct{}

func NewRouter(apiKey, baseURL string) *Router {
	log.Println("✅ 单技能意图路由已启用（history-mirror + chat）")
	return &Router{}
}

func (r *Router) Detect(message string) (*domain.IntentResult, error) {
	msg := strings.TrimSpace(message)
	if msg == "" {
		return &domain.IntentResult{Intent: "help", Query: ""}, nil
	}

	// 1) 命令 /mirror 触发镜像分析
	if m := mirrorCmdPattern.FindStringSubmatch(msg); len(m) >= 2 {
		return &domain.IntentResult{
			Intent: "mirror",
			Query:  strings.TrimSpace(m[1]),
		}, nil
	}

	if introPattern.MatchString(msg) {
		return &domain.IntentResult{Intent: "intro", Query: ""}, nil
	}
	// 仅明确「帮助/怎么用」等走帮助；问候（你好、你好啊、嗨等）走聊天，不判为 help
	if helpPattern.MatchString(msg) {
		return &domain.IntentResult{Intent: "help", Query: ""}, nil
	}
	if greetPattern.MatchString(msg) {
		return &domain.IntentResult{Intent: "chat", Query: msg}, nil
	}
	// 宽松匹配：句首是常见问候也走聊天（如「你好啊」「你好呀」）
	if greetingLike(msg) {
		return &domain.IntentResult{Intent: "chat", Query: msg}, nil
	}

	// 2) 战略/历史镜像关键词触发镜像分析
	if mirrorKeywordPattern.MatchString(msg) {
		return &domain.IntentResult{
			Intent: "mirror",
			Query:  msg,
		}, nil
	}

	// 3) 其余全部走聊天
	return &domain.IntentResult{Intent: "chat", Query: msg}, nil
}

// greetingLike 判断是否像纯问候（你好啊、你好呀、在吗等），走聊天不触发分析；过长不判为问候。
func greetingLike(msg string) bool {
	msg = strings.TrimSpace(msg)
	runes := []rune(msg)
	if len(runes) < 1 || len(runes) > 8 {
		return false
	}
	lower := strings.ToLower(msg)
	prefixes := []string{"你好", "嗨", "哈喽", "在吗", "hi", "hello", "hey"}
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) || strings.HasPrefix(msg, p) {
			return true
		}
	}
	return false
}

