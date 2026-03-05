package intent

import (
	"log"
	"regexp"
	"strings"

	"history-mirror-officer-go/internal/domain"
)

var (
	mirrorCmdPattern      = regexp.MustCompile(`(?i)^/mirror\s*(.*)$`)
	duelCmdPattern        = regexp.MustCompile(`(?i)^/duel\s*(.*)$`)
	roastCmdPattern       = regexp.MustCompile(`(?i)^/roast\s*(.*)$`)
	photoCmdPattern       = regexp.MustCompile(`(?i)^/photo\s*(.*)$`)
	photoPlanCmdPattern   = regexp.MustCompile(`(?i)^/photoplan\s*(.*)$`)
	photoParamsCmdPattern = regexp.MustCompile(`(?i)^/photoparams\s*(.*)$`)

	helpPattern  = regexp.MustCompile(`(?i)^(help|/help|帮助|怎么用|能做什么|功能|指令|命令)`)
	introPattern = regexp.MustCompile(`(?i)^(intro|/intro|你是谁|你是做什么的|自我介绍|介绍下你自己)`)
	greetPattern = regexp.MustCompile(`(?i)^(你好|嗨|哈喽|在吗|hi|hello)[\s!！,.。~]*$`)

	mirrorKeywordPattern = regexp.MustCompile(`(?i)(历史|镜像|复盘|战略|路线|拐点|对标|以史为鉴|失败教训|窗口期|组织惯性|风险预警|可迁移原则)`)
)

var (
	photoDomainKeywords = []string{
		"拍照", "摄影", "照片", "拍摄", "构图", "光线", "曝光", "iso", "快门", "光圈", "焦段", "焦距", "白平衡", "夜景", "人像", "景深",
	}
	photoPlanKeywords = []string{
		"拍摄计划", "拍摄清单", "流程", "机位", "分镜", "shot list", "脚本", "排程", "规划",
	}
	photoParamsKeywords = []string{
		"参数", "快门", "光圈", "iso", "曝光", "焦段", "焦距", "白平衡", "ev",
	}
	photoAnalysisKeywords = []string{
		"分析", "建议", "改进", "怎么拍", "哪里有问题", "帮我看", "点评",
	}
	mirrorDuelKeywords = []string{
		"a/b", "ab", "二选一", "路线对比", "对战", "两条路", "哪个方案", "先做哪个",
	}
	mirrorRoastKeywords = []string{
		"反方", "挑刺", "找盲点", "审计", "打脸", "反驳",
	}
)

// Router 多技能意图路由：命令优先，其次按 skill 关键词打分，最后回退 chat。
type Router struct{}

func NewRouter(apiKey, baseURL string) *Router {
	log.Println("✅ 多技能意图路由已启用（history-mirror + photo-analysis + chat）")
	return &Router{}
}

func (r *Router) Detect(message string) (*domain.IntentResult, error) {
	msg := strings.TrimSpace(message)
	if msg == "" {
		return &domain.IntentResult{Intent: "help", Query: ""}, nil
	}

	// 1) 显式命令优先（最高优先级）
	if m := mirrorCmdPattern.FindStringSubmatch(msg); len(m) >= 2 {
		return &domain.IntentResult{
			Intent: "mirror",
			Query:  strings.TrimSpace(m[1]),
		}, nil
	}
	if m := duelCmdPattern.FindStringSubmatch(msg); len(m) >= 2 {
		return &domain.IntentResult{
			Intent: "duel",
			Query:  strings.TrimSpace(m[1]),
		}, nil
	}
	if m := roastCmdPattern.FindStringSubmatch(msg); len(m) >= 2 {
		return &domain.IntentResult{
			Intent: "roast",
			Query:  strings.TrimSpace(m[1]),
		}, nil
	}
	if m := photoPlanCmdPattern.FindStringSubmatch(msg); len(m) >= 2 {
		return &domain.IntentResult{
			Intent: "photoplan",
			Query:  strings.TrimSpace(m[1]),
		}, nil
	}
	if m := photoParamsCmdPattern.FindStringSubmatch(msg); len(m) >= 2 {
		return &domain.IntentResult{
			Intent: "photoparams",
			Query:  strings.TrimSpace(m[1]),
		}, nil
	}
	if m := photoCmdPattern.FindStringSubmatch(msg); len(m) >= 2 {
		return &domain.IntentResult{
			Intent: "photo",
			Query:  strings.TrimSpace(m[1]),
		}, nil
	}

	// 2) 系统意图（help/intro/greet）
	if introPattern.MatchString(msg) {
		return &domain.IntentResult{Intent: "intro", Query: ""}, nil
	}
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

	// 3) 多 skill 关键词路由（显式冲突优先级：photoplan > photoparams > photo > roast > duel > mirror）
	if isPhotoDomain(msg) && hasAnyKeyword(msg, photoPlanKeywords) {
		return &domain.IntentResult{Intent: "photoplan", Query: msg}, nil
	}
	if isPhotoDomain(msg) && hasAnyKeyword(msg, photoParamsKeywords) {
		return &domain.IntentResult{Intent: "photoparams", Query: msg}, nil
	}
	if isPhotoDomain(msg) && hasAnyKeyword(msg, photoAnalysisKeywords) {
		return &domain.IntentResult{Intent: "photo", Query: msg}, nil
	}
	if hasAnyKeyword(msg, mirrorRoastKeywords) && mirrorKeywordPattern.MatchString(msg) {
		return &domain.IntentResult{Intent: "roast", Query: msg}, nil
	}
	if hasAnyKeyword(msg, mirrorDuelKeywords) && mirrorKeywordPattern.MatchString(msg) {
		return &domain.IntentResult{Intent: "duel", Query: msg}, nil
	}
	if mirrorKeywordPattern.MatchString(msg) {
		return &domain.IntentResult{
			Intent: "mirror",
			Query:  msg,
		}, nil
	}

	// 4) 其余全部走聊天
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

func isPhotoDomain(msg string) bool {
	return hasAnyKeyword(msg, photoDomainKeywords)
}

func hasAnyKeyword(msg string, keywords []string) bool {
	lower := strings.ToLower(msg)
	for _, kw := range keywords {
		kw = strings.TrimSpace(strings.ToLower(kw))
		if kw == "" {
			continue
		}
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
