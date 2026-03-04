package image

import (
	"strings"
	"testing"
)

func TestBuildStylePromptDefaultStyle(t *testing.T) {
	prompt := buildStylePrompt("雨夜街头的猫咪侦探", "")
	if !strings.Contains(prompt, "雨夜街头的猫咪侦探") {
		t.Fatalf("expected original prompt to be preserved")
	}
	if !strings.Contains(prompt, "高可读视觉风格") {
		t.Fatalf("expected default style to be injected")
	}
}

func TestBuildStylePromptRespectExplicitUserStyle(t *testing.T) {
	prompt := buildStylePrompt("画一只猫，二次元风格，蓝紫霓虹", "")
	if !strings.Contains(prompt, "严格保留用户指定风格") {
		t.Fatalf("expected explicit style safeguard instruction")
	}
}

func TestBuildStylePromptCustomStylePreset(t *testing.T) {
	custom := "使用低饱和胶片质感与柔和边缘。"
	prompt := buildStylePrompt("海边黄昏少女", custom)
	if !strings.Contains(prompt, custom) {
		t.Fatalf("expected custom style preset to be injected")
	}
}

func TestNewGeneratorDefaults(t *testing.T) {
	g := NewGenerator(Config{})
	if g.cfg.Model != "gpt-image-1" {
		t.Fatalf("expected default model gpt-image-1, got %s", g.cfg.Model)
	}
	if g.cfg.Quality != "high" {
		t.Fatalf("expected default quality high, got %s", g.cfg.Quality)
	}
}
