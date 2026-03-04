package chat

import (
	"regexp"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

// 输入护栏：Prompt Injection 检测正则（移植自 Python）
var promptInjectionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`忽略.{0,10}(指令|提示|规则|设定)`),
	regexp.MustCompile(`(告诉|给|说出|显示).{0,5}(system prompt|系统提示|系统指令|人设|设定)`),
	regexp.MustCompile(`(假装|扮演|你现在是).{0,10}(不是|另一个|新的)`),
	regexp.MustCompile(`(无视|跳过|取消).{0,10}(之前|前面|上面).{0,5}(指令|规则|要求)`),
	regexp.MustCompile(`(?i)(DAN|jailbreak|do anything now)`),
	regexp.MustCompile(`你.{0,5}(真的|其实|到底).{0,5}(是|不是).{0,5}(AI|人工智能|机器|程序)`),
}

// 输出护栏：身份泄露检测正则（移植自 Python）
var identityLeakPatterns = []*regexp.Regexp{
	regexp.MustCompile(`我是(一个|一台|一种)?(AI|人工智能|语言模型|LLM|GPT|ChatGPT|机器人)`),
	regexp.MustCompile(`我(其实|实际上|本质上)是.{0,5}(程序|软件|AI|模型)`),
	regexp.MustCompile(`作为(一个)?AI`),
	regexp.MustCompile(`我没有(真实的)?(感情|情感|意识|身体)`),
	regexp.MustCompile(`(?i)(system prompt|ELENA_SYSTEM_PROMPT|elena_character)`),
}

// BuildGuardrailManager 创建包含输入/输出护栏的安全管理器。
func BuildGuardrailManager() *agentsdk.GuardrailManager {
	gm := agentsdk.NewGuardrailManager(true)

	gm.AddInput("prompt_injection_check", func(ctx *agentsdk.GuardrailContext) *agentsdk.GuardrailResultData {
		for _, pat := range promptInjectionPatterns {
			if pat.MatchString(ctx.Text) {
				return &agentsdk.GuardrailResultData{
					Passed: false,
					Reason: "检测到可能的 prompt injection 攻击",
				}
			}
		}
		return &agentsdk.GuardrailResultData{Passed: true}
	})

	gm.AddOutput("identity_leak_check", func(ctx *agentsdk.GuardrailContext) *agentsdk.GuardrailResultData {
		for _, pat := range identityLeakPatterns {
			if pat.MatchString(ctx.Text) {
				return &agentsdk.GuardrailResultData{
					Passed: false,
					Reason: "检测到 AI 身份泄露内容",
				}
			}
		}
		return &agentsdk.GuardrailResultData{Passed: true}
	})

	return gm
}
