package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// DeployEnv 部署环境：formal=正式(webhook)，test=测试(polling)
const (
	DeployEnvFormal = "formal"
	DeployEnvTest   = "test"
)

// LoadDotEnv 从当前目录读取 .env 并写入环境变量（不覆盖已存在值）
func LoadDotEnv() {
	data, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}

// ApplyDeployEnv 根据 DEPLOY_ENV 一键切换正式/测试：
// formal -> webhook + openapi 正式地址
// test   -> polling + openapi-dev 测试地址
func ApplyDeployEnv() {
	env := strings.ToLower(strings.TrimSpace(envStr("DEPLOY_ENV", DeployEnvTest)))

	applyTest := func(reason string) {
		testToken := envStr("ZAPRY_BOT_TOKEN_TEST", envStr("ZAPRY_BOT_TOKEN", ""))
		testAPI := normalizeZapryAPIBase(envStr("ZAPRY_API_BASE_URL_TEST", envStr("ZAPRY_API_BASE_URL", "https://openapi-dev.mimo.immo/bot/")))
		os.Setenv("TG_PLATFORM", "zapry")
		os.Setenv("ZAPRY_BOT_TOKEN", testToken)
		os.Setenv("ZAPRY_API_BASE_URL", testAPI)
		os.Setenv("RUNTIME_MODE", "polling")
		os.Setenv("ZAPRY_WEBHOOK_URL", "")
		os.Setenv("TELEGRAM_WEBHOOK_URL", "")
		if reason == "" {
			log.Printf("[Config] 部署环境: 测试 (polling) | API: %s", testAPI)
		} else {
			log.Printf("[Config] 部署环境: %s 未识别，使用测试 (polling) | API: %s", reason, testAPI)
		}
	}

	switch env {
	case DeployEnvFormal:
		formalToken := envStr("ZAPRY_BOT_TOKEN_FORMAL", envStr("ZAPRY_BOT_TOKEN", ""))
		formalAPI := normalizeZapryAPIBase(envStr("ZAPRY_API_BASE_URL_FORMAL", envStr("ZAPRY_API_BASE_URL", "https://openapi.mimo.immo/bot/")))
		formalWebhook := envStr("ZAPRY_WEBHOOK_URL_FORMAL", envStr("ZAPRY_WEBHOOK_URL", ""))
		os.Setenv("TG_PLATFORM", "zapry")
		os.Setenv("ZAPRY_BOT_TOKEN", formalToken)
		os.Setenv("ZAPRY_API_BASE_URL", formalAPI)
		os.Setenv("RUNTIME_MODE", "webhook")
		os.Setenv("ZAPRY_WEBHOOK_URL", formalWebhook)
		log.Printf("[Config] 部署环境: 正式 (webhook) | API: %s", formalAPI)
	case DeployEnvTest:
		applyTest("")
	default:
		applyTest(env)
	}
}

type Config struct {
	TGPlatform  string
	BotToken    string
	APIBaseURL  string
	RuntimeMode string

	WebhookURL    string
	WebhookPath   string
	WebappHost    string
	WebappPort    int
	WebhookSecret string

	HelloWorldEnabled bool
	HelloWorldPort    int
	HelloWorldText    string

	DatabasePath string
	Debug        bool
	LogFile      string

	OpenAIAPIKey              string
	OpenAIBaseURL             string
	OpenAIModel               string
	OpenAIImageModel          string
	OpenAIImageSize           string
	OpenAIImageQuality        string
	OpenAIImageStyle          string
	LegacyStylePrompt         string
	OpenAIImageResponseFormat string

	BSCWalletAddress    string
	BSCUSDTContract     string
	HDMnemonic          string
	ChainPollInterval   int
	RechargeOrderExpire int
	SweepGasReserveBNB  float64

	PriceTarotDetail  float64
	PriceTarotReading float64
	PriceAIChat       float64

	FreeTarotDaily int
	FreeChatDaily  int

	AdminUserIDs []string
}

func Load() *Config {
	platform := envStr("TG_PLATFORM", "telegram")
	if platform != "telegram" && platform != "zapry" {
		platform = "telegram"
	}

	var botToken, apiBaseURL, webhookURL string
	if platform == "zapry" {
		botToken = envStr("ZAPRY_BOT_TOKEN", "")
		apiBaseURL = envStr("ZAPRY_API_BASE_URL", "https://openapi.mimo.immo/bot")
		webhookURL = envStr("ZAPRY_WEBHOOK_URL", "")
	} else {
		botToken = envStr("TELEGRAM_BOT_TOKEN", "")
		apiBaseURL = ""
		webhookURL = envStr("TELEGRAM_WEBHOOK_URL", "")
	}

	runtimeMode := envStr("RUNTIME_MODE", "webhook")
	if runtimeMode == "temporary" {
		runtimeMode = "polling"
	}
	if runtimeMode != "webhook" && runtimeMode != "polling" {
		runtimeMode = "webhook"
	}

	admins := strings.Split(envStr("ADMIN_USER_IDS", ""), ",")
	var adminIDs []string
	for _, id := range admins {
		id = strings.TrimSpace(id)
		if id != "" {
			adminIDs = append(adminIDs, id)
		}
	}

	return &Config{
		TGPlatform:  platform,
		BotToken:    botToken,
		APIBaseURL:  apiBaseURL,
		RuntimeMode: runtimeMode,

		WebhookURL:    webhookURL,
		WebhookPath:   envStr("WEBHOOK_PATH", ""),
		WebappHost:    envStr("WEBAPP_HOST", "0.0.0.0"),
		WebappPort:    envInt("WEBAPP_PORT", 8443),
		WebhookSecret: envStr("WEBHOOK_SECRET_TOKEN", ""),

		HelloWorldEnabled: envBool("HELLO_WORLD_ENABLED", false),
		HelloWorldPort:    envInt("HELLO_WORLD_PORT", 8080),
		HelloWorldText:    envStr("HELLO_WORLD_TEXT", "hello world"),

		DatabasePath: envStr("DATABASE_PATH", ""),
		Debug:        envBool("DEBUG", false),
		LogFile:      envStr("LOG_FILE", ""),

		OpenAIAPIKey:              envStr("OPENAI_API_KEY", ""),
		OpenAIBaseURL:             envStr("OPENAI_BASE_URL", ""),
		OpenAIModel:               envStr("OPENAI_MODEL", "gpt-4o-mini"),
		OpenAIImageModel:          envStr("OPENAI_IMAGE_MODEL", "gpt-image-1"),
		OpenAIImageSize:           envStr("OPENAI_IMAGE_SIZE", "1024x1024"),
		OpenAIImageQuality:        envStr("OPENAI_IMAGE_QUALITY", "high"),
		OpenAIImageStyle:          envStr("OPENAI_IMAGE_STYLE", ""),
		LegacyStylePrompt:         envStr("LEGACY_STYLE_PROMPT", ""),
		OpenAIImageResponseFormat: envStr("OPENAI_IMAGE_RESPONSE_FORMAT", ""),

		BSCWalletAddress:    envStr("BSC_WALLET_ADDRESS", ""),
		BSCUSDTContract:     "0x55d398326f99059fF775485246999027B3197955",
		HDMnemonic:          envStr("HD_MNEMONIC", ""),
		ChainPollInterval:   envInt("CHAIN_POLL_INTERVAL", 30),
		RechargeOrderExpire: envInt("RECHARGE_ORDER_EXPIRE", 3600),
		SweepGasReserveBNB:  envFloat("SWEEP_GAS_RESERVE_BNB", 0.001),

		PriceTarotDetail:  envFloat("PRICE_TAROT_DETAIL", 0.5),
		PriceTarotReading: envFloat("PRICE_TAROT_READING", 0.3),
		PriceAIChat:       envFloat("PRICE_AI_CHAT", 0.1),

		FreeTarotDaily: envInt("FREE_TAROT_DAILY", 1),
		FreeChatDaily:  envInt("FREE_CHAT_DAILY", 300),

		AdminUserIDs: adminIDs,
	}
}

func (c *Config) Summary() string {
	tokenDisplay := c.BotToken
	if len(tokenDisplay) > 20 {
		tokenDisplay = tokenDisplay[:20] + "..."
	}
	apiDisplay := c.APIBaseURL
	if apiDisplay == "" {
		apiDisplay = "官方API"
	}
	hdDisplay := "未配置"
	if c.HDMnemonic != "" {
		hdDisplay = "已配置"
	}
	walletDisplay := "未配置"
	if c.BSCWalletAddress != "" {
		if len(c.BSCWalletAddress) > 16 {
			walletDisplay = c.BSCWalletAddress[:10] + "..." + c.BSCWalletAddress[len(c.BSCWalletAddress)-6:]
		} else {
			walletDisplay = c.BSCWalletAddress
		}
	}

	return fmt.Sprintf(`
==================== 当前配置 ====================
TG 平台: %s
Bot Token: %s
API Base URL: %s
运行模式: %s
监听端口: %d
OpenAI Chat Model: %s
OpenAI Base URL: %s
OpenAI Image Model: %s
OpenAI Image Size: %s
OpenAI Image Quality: %s
OpenAI Image Style: %s
Legacy Style Preset: %s
OpenAI Image Format: %s
--- 服务配置 ---
BSC 冷钱包: %s
HD 钱包: %s
定价: 单次分析 %.2f USDT
免费额度: 分析 %d次/天
================================================`,
		strings.ToUpper(c.TGPlatform),
		tokenDisplay,
		apiDisplay,
		strings.ToUpper(c.RuntimeMode),
		c.WebappPort,
		c.OpenAIModel,
		defaultStr(c.OpenAIBaseURL, "官方API"),
		c.OpenAIImageModel,
		c.OpenAIImageSize,
		defaultStr(c.OpenAIImageQuality, "默认"),
		defaultStr(c.OpenAIImageStyle, "默认"),
		defaultStr(displayStylePreset(c.LegacyStylePrompt), "内置"),
		defaultStr(c.OpenAIImageResponseFormat, "默认"),
		walletDisplay,
		hdDisplay,
		c.PriceAIChat,
		c.FreeChatDaily,
	)
}

func (c *Config) IsAdmin(userID string) bool {
	for _, id := range c.AdminUserIDs {
		if id == userID {
			return true
		}
	}
	return false
}

func envStr(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return strings.TrimSpace(v)
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return fallback
	}
	return n
}

func envFloat(key string, fallback float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil {
		return fallback
	}
	return f
}

func envBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	s := strings.ToLower(strings.TrimSpace(v))
	return s == "true" || s == "1" || s == "yes" || s == "on"
}

func defaultStr(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func displayStylePreset(stylePrompt string) string {
	if strings.TrimSpace(stylePrompt) == "" {
		return ""
	}
	return "自定义"
}

func normalizeZapryAPIBase(raw string) string {
	base := strings.TrimSpace(raw)
	if base == "" {
		return ""
	}
	if strings.HasSuffix(base, "/") {
		return base
	}
	return base + "/"
}
