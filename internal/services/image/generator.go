package image

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

type Config struct {
	APIKey         string
	BaseURL        string
	Model          string
	Size           string
	Quality        string
	Style          string
	StylePrompt    string
	ResponseFormat string
}

type GenerateResult struct {
	URL           string
	Bytes         []byte
	RevisedPrompt string
}

type Generator struct {
	client *openai.Client
	cfg    Config
}

const defaultStylePrompt = "保持高可读视觉风格：叙事感构图、清晰层次、重点突出、画面主体明确。"

func NewGenerator(cfg Config) *Generator {
	trimmedKey := strings.TrimSpace(cfg.APIKey)
	if cfg.Model == "" {
		cfg.Model = "gpt-image-1"
	}
	if cfg.Size == "" {
		cfg.Size = "1024x1024"
	}
	if strings.TrimSpace(cfg.Quality) == "" {
		cfg.Quality = "high"
	}
	if trimmedKey == "" {
		log.Println("⚠️ 图片生成服务未启用：OPENAI_API_KEY 为空")
		return &Generator{cfg: cfg}
	}

	clientCfg := openai.DefaultConfig(trimmedKey)
	if strings.TrimSpace(cfg.BaseURL) != "" {
		clientCfg.BaseURL = strings.TrimSpace(cfg.BaseURL)
	}

	log.Printf("✅ 图片生成服务已初始化 | model=%s size=%s", cfg.Model, cfg.Size)
	return &Generator{
		client: openai.NewClientWithConfig(clientCfg),
		cfg:    cfg,
	}
}

func (g *Generator) Available() bool {
	return g != nil && g.client != nil
}

func (g *Generator) Generate(prompt, userID string) (*GenerateResult, error) {
	if !g.Available() {
		return nil, errors.New("image generator not initialized")
	}

	p := strings.TrimSpace(prompt)
	if p == "" {
		return nil, errors.New("prompt is empty")
	}
	finalPrompt := buildStylePrompt(p, g.cfg.StylePrompt)

	req := openai.ImageRequest{
		Model:  strings.TrimSpace(g.cfg.Model),
		Prompt: finalPrompt,
		N:      1,
		Size:   strings.TrimSpace(g.cfg.Size),
		User:   strings.TrimSpace(userID),
	}
	if q := strings.TrimSpace(g.cfg.Quality); q != "" {
		req.Quality = q
	}
	if style := strings.TrimSpace(g.cfg.Style); style != "" {
		req.Style = style
	}
	if rf := strings.TrimSpace(g.cfg.ResponseFormat); rf != "" {
		req.ResponseFormat = rf
	}

	resp, err := g.client.CreateImage(context.Background(), req)
	if err != nil {
		return nil, fmt.Errorf("create image failed: %w", err)
	}
	if len(resp.Data) == 0 {
		return nil, errors.New("empty image response")
	}

	item := resp.Data[0]
	result := &GenerateResult{
		URL:           strings.TrimSpace(item.URL),
		RevisedPrompt: strings.TrimSpace(item.RevisedPrompt),
	}

	if result.URL == "" && strings.TrimSpace(item.B64JSON) != "" {
		decoded, decodeErr := decodeImageBase64(item.B64JSON)
		if decodeErr != nil {
			return nil, fmt.Errorf("decode base64 image failed: %w", decodeErr)
		}
		result.Bytes = decoded
	}

	if result.URL == "" && len(result.Bytes) == 0 {
		return nil, errors.New("image response has no url and bytes")
	}

	return result, nil
}

func buildStylePrompt(userPrompt, stylePreset string) string {
	userPrompt = strings.TrimSpace(userPrompt)
	if userPrompt == "" {
		return ""
	}
	stylePrompt := strings.TrimSpace(stylePreset)
	if stylePrompt == "" {
		stylePrompt = defaultStylePrompt
	}
	if stylePrompt == "" {
		return userPrompt
	}

	if hasExplicitStyleHint(userPrompt) {
		return strings.Join([]string{
			userPrompt,
			"在严格保留用户指定风格的前提下，补充叙事与质感细节，避免改变主体与风格方向。",
		}, "\n\n")
	}

	return strings.Join([]string{
		userPrompt,
		stylePrompt,
	}, "\n\n")
}

func hasExplicitStyleHint(prompt string) bool {
	lower := strings.ToLower(strings.TrimSpace(prompt))
	styleHints := []string{
		"风格", "写实", "写实风", "二次元", "动漫", "赛博朋克", "油画", "水彩", "像素",
		"插画风", "电影感", "photorealistic", "realistic", "anime", "watercolor", "oil painting",
	}
	for _, hint := range styleHints {
		if strings.Contains(lower, hint) {
			return true
		}
	}
	return false
}

func decodeImageBase64(raw string) ([]byte, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, errors.New("empty base64 data")
	}
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.RawStdEncoding.DecodeString(s)
}
