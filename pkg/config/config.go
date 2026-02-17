package config

import (
	"fmt"
	"os"

	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	LLMProvider      string
	LLMBaseURL       string
	LLMAPIKey        string
	LLMModel         string
	
	AWSRegion        string
	BedrockModel     string

	MaxSteps        int
	StepDelay       float64
	StuckThreshold  int
	VisionMode      string
	MaxElements     int
	MaxHistorySteps int
	StreamingEnabled bool
	MaxRetries      int

	ADBPath             string
	ScreenDumpPath      string
	LocalDumpPath       string
	DeviceScreenshotPath string
	LocalScreenshotPath  string
	LogDir              string
	ADBRemoteAddr       string
	TelegramBotToken    string
	TelegramAllowedUsers []string
}

var AppConfig *Config

func Load() error {
	_ = godotenv.Load()

	AppConfig = &Config{
		LLMProvider:      getEnv("LLM_PROVIDER", "openai"),
		LLMBaseURL:       getEnv("LLM_BASE_URL", "https://api.openai.com/v1"),
		LLMAPIKey:        getEnv("LLM_API_KEY", ""), 
		LLMModel:         getEnv("LLM_MODEL", "gpt-4o"),

		AWSRegion:        getEnv("AWS_REGION", "us-east-1"),
		BedrockModel:     getEnv("BEDROCK_MODEL", "anthropic.claude-3-5-sonnet-20240620-v1:0"),

		MaxSteps:         getEnvInt("MAX_STEPS", 30),
		StepDelay:        getEnvFloat("STEP_DELAY", 2.0),
		StuckThreshold:   getEnvInt("STUCK_THRESHOLD", 3),
		VisionMode:       getEnv("VISION_MODE", "fallback"),
		MaxElements:      getEnvInt("MAX_ELEMENTS", 40),
		MaxHistorySteps:  getEnvInt("MAX_HISTORY_STEPS", 10),
		StreamingEnabled: getEnvBool("STREAMING_ENABLED", true),
		MaxRetries:       getEnvInt("MAX_RETRIES", 3),

		ADBPath:              getEnv("ADB_PATH", "adb"), 
		ScreenDumpPath:       "/sdcard/window_dump.xml",
		LocalDumpPath:        "window_dump.xml",
		DeviceScreenshotPath: "/sdcard/screen.png",
		LocalScreenshotPath:  "screen.png",
		LogDir:               "logs",
		ADBRemoteAddr:        getEnv("ADB_REMOTE_ADDR", ""),
		TelegramBotToken:     getEnv("TELEGRAM_BOT_TOKEN", ""),
		TelegramAllowedUsers: strings.Split(getEnv("TELEGRAM_ALLOWED_USERS", ""), ","),
	}

	if AppConfig.LLMAPIKey == "" {
		if k := getEnv("OPENAI_API_KEY", ""); k != "" { AppConfig.LLMAPIKey = k }
		if k := getEnv("GROQ_API_KEY", ""); k != "" { AppConfig.LLMAPIKey = k }
		if k := getEnv("OPENROUTER_API_KEY", ""); k != "" { AppConfig.LLMAPIKey = k }
	}
	
	if AppConfig.LLMBaseURL == "https://api.openai.com/v1" {
		if url := getEnv("OLLAMA_BASE_URL", ""); url != "" { AppConfig.LLMBaseURL = url }
	}
	
	if AppConfig.LLMModel == "gpt-4o" {
		if m := getEnv("GROQ_MODEL", ""); m != "" { AppConfig.LLMModel = m }
		if m := getEnv("OLLAMA_MODEL", ""); m != "" { AppConfig.LLMModel = m }
		if m := getEnv("OPENROUTER_MODEL", ""); m != "" { AppConfig.LLMModel = m }
	}

	return validate()
}

func validate() error {
	if AppConfig.LLMProvider != "bedrock" && AppConfig.LLMAPIKey == "" && !strings.Contains(AppConfig.LLMBaseURL, "localhost") {
		return fmt.Errorf("LLM_API_KEY is required for %s provider", AppConfig.LLMProvider)
	}
	return nil
}

func (c *Config) GetModel() string {
	return c.LLMModel
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, exists := os.LookupEnv(key); exists {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if value, exists := os.LookupEnv(key); exists {
		if f, err := strconv.ParseFloat(value, 64); err == nil {
			return f
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		return strings.ToLower(value) == "true" || value == "1"
	}
	return fallback
}


