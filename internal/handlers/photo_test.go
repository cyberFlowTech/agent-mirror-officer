package handlers

import (
	"errors"
	"strings"
	"sync"
	"testing"
)

func resetPhotoSkillPromptForTest() {
	photoSkillPromptOnce = sync.Once{}
	photoSkillPrompt = ""
}

func withMockPhotoSkillLoader(t *testing.T, loader func() (string, error)) {
	t.Helper()
	orig := loadPhotoSkillFn
	loadPhotoSkillFn = loader
	t.Cleanup(func() {
		loadPhotoSkillFn = orig
		resetPhotoSkillPromptForTest()
	})
	resetPhotoSkillPromptForTest()
}

func TestPhotoSkillPromptText_LoadSkillSuccess(t *testing.T) {
	withMockPhotoSkillLoader(t, func() (string, error) {
		return "mock photo skill content", nil
	})

	got := photoSkillPromptText()
	if !strings.Contains(got, "mock photo skill content") {
		t.Fatalf("expected skill content in prompt, got: %s", got)
	}
}

func TestPhotoSkillPromptText_FallbackWhenSkillUnavailable(t *testing.T) {
	withMockPhotoSkillLoader(t, func() (string, error) {
		return "", errors.New("skill not found")
	})

	got := photoSkillPromptText()
	if !strings.Contains(got, "skill 文件不可用") {
		t.Fatalf("expected fallback notice in prompt, got: %s", got)
	}
}

func TestBuildPhotoAnalysisInstruction(t *testing.T) {
	withMockPhotoSkillLoader(t, func() (string, error) {
		return "skill scaffold", nil
	})

	scene := "夜景人像，人物偏暗"
	got := buildPhotoAnalysisInstruction(scene, true)
	if !strings.Contains(got, scene) {
		t.Fatalf("expected scene in instruction, got: %s", got)
	}
	if !strings.Contains(got, "若缺少 EXIF") {
		t.Fatalf("expected EXIF hint when hasPhoto=true, got: %s", got)
	}
	if !strings.Contains(got, "skill scaffold") {
		t.Fatalf("expected skill scaffold in instruction, got: %s", got)
	}
}

func TestBuildPhotoPlanInstruction(t *testing.T) {
	withMockPhotoSkillLoader(t, func() (string, error) {
		return "skill scaffold", nil
	})

	got := buildPhotoPlanInstruction("咖啡店人像，30分钟出片")
	for _, key := range []string{
		"拍摄目标拆解",
		"机位与构图清单",
		"现场流程",
		"失败预案",
		"最小可行成果（MVA）",
	} {
		if !strings.Contains(got, key) {
			t.Fatalf("expected %q in instruction, got: %s", key, got)
		}
	}
}

func TestBuildPhotoParamsInstruction(t *testing.T) {
	withMockPhotoSkillLoader(t, func() (string, error) {
		return "skill scaffold", nil
	})

	got := buildPhotoParamsInstruction("夜景街拍，手机主摄")
	for _, key := range []string{
		"推荐参数",
		"三档备选",
		"常见翻车点与补救动作",
		"一句执行口令",
	} {
		if !strings.Contains(got, key) {
			t.Fatalf("expected %q in instruction, got: %s", key, got)
		}
	}
}

func TestExtractCommandPayload_WithBotUsername(t *testing.T) {
	got := extractCommandPayload("/photo@MirrorBot 夜景人像", "photo")
	if got != "夜景人像" {
		t.Fatalf("payload=%q, want 夜景人像", got)
	}
}

func TestExtractCommandPayload_OnlyCommand(t *testing.T) {
	got := extractCommandPayload("/photo@MirrorBot", "photo")
	if got != "" {
		t.Fatalf("payload=%q, want empty", got)
	}
}
