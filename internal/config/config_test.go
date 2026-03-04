package config

import "testing"

func TestLoadImageDefaults(t *testing.T) {
	t.Setenv("OPENAI_IMAGE_MODEL", "")
	t.Setenv("OPENAI_IMAGE_QUALITY", "")
	t.Setenv("LEGACY_STYLE_PROMPT", "")

	cfg := Load()
	if cfg.OpenAIImageModel != "gpt-image-1" {
		t.Fatalf("expected default image model gpt-image-1, got %s", cfg.OpenAIImageModel)
	}
	if cfg.OpenAIImageQuality != "high" {
		t.Fatalf("expected default image quality high, got %s", cfg.OpenAIImageQuality)
	}
	if cfg.LegacyStylePrompt != "" {
		t.Fatalf("expected empty custom style prompt by default")
	}
}

func TestDisplayStylePreset(t *testing.T) {
	if got := displayStylePreset(""); got != "" {
		t.Fatalf("expected empty preset marker for default style, got %s", got)
	}
	if got := displayStylePreset("custom-style"); got != "自定义" {
		t.Fatalf("expected custom marker, got %s", got)
	}
}
