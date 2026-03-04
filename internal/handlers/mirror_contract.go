package handlers

import "strings"

var mirrorRequiredFields = []string{
	"反例提醒",
	"成功概率区间",
	"可验证假设卡",
	"建议下一步（MVA）",
}

// ValidateMirrorV2Output 校验镜像输出是否包含 V2 必填字段，返回缺失字段列表。
func ValidateMirrorV2Output(text string) []string {
	content := strings.TrimSpace(text)
	if content == "" {
		return append([]string{}, mirrorRequiredFields...)
	}

	missing := make([]string, 0, len(mirrorRequiredFields))
	if !containsAny(content, "反例提醒", "反例") {
		missing = append(missing, "反例提醒")
	}
	if !containsAny(content, "成功概率区间", "概率区间") {
		missing = append(missing, "成功概率区间")
	}
	if !hasHypothesisCard(content) {
		missing = append(missing, "可验证假设卡")
	}
	if !containsAny(content, "建议下一步（MVA）", "建议下一步(MVA)", "建议下一步", "MVA") {
		missing = append(missing, "建议下一步（MVA）")
	}
	return missing
}

func containsAny(text string, labels ...string) bool {
	for _, label := range labels {
		if strings.Contains(text, label) {
			return true
		}
	}
	return false
}

func hasHypothesisCard(text string) bool {
	if containsAny(text, "可验证假设卡") {
		return true
	}
	return containsAny(text, "假设") &&
		containsAny(text, "指标") &&
		containsAny(text, "阈值") &&
		containsAny(text, "止损线")
}

func buildMirrorRepairInstruction(topic, draft string, missing []string) string {
	return "你上一次镜像分析结果缺少 V2 必填项，请在不丢失原有信息的前提下重写并补齐：\n" +
		"缺失项：" + strings.Join(missing, "、") + "\n\n" +
		"必须包含并清晰标注：\n" +
		"1) 反例提醒\n2) 成功概率区间\n3) 可验证假设卡（含假设/指标/阈值/止损线/7天窗口）\n4) 建议下一步（MVA）\n\n" +
		"当前议题：" + strings.TrimSpace(topic) + "\n\n" +
		"上次初稿：\n" + strings.TrimSpace(draft)
}

