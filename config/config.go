package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wkqco33/wcli/config"
)

// AppConfig 설정 정보
type AppConfig struct {
	CheckInterval   time.Duration `wconf:"check_interval" default:"10s"`
	CPUThreshold    float64       `wconf:"cpu_threshold" default:"90.0"`
	MemoryThreshold float64       `wconf:"memory_threshold" default:"90.0"`
	AzureEndpoint   string        `wconf:"azure_endpoint"`
	AzureOpenAIKey  string        `wconf:"azure_api_key"`
	AzureDeployment string        `wconf:"azure_deployment"`
	LLMProvider     string        `wconf:"llm_provider" default:"azure"`
	OllamaEndpoint  string        `wconf:"ollama_endpoint" default:"http://localhost:11434"`
	OllamaModel     string        `wconf:"ollama_model" default:"deepseek-v4.1-flash:1214-cloud"`
	BotToken        string        `wconf:"bot_token"`
	CooldownPeriod  time.Duration `wconf:"cooldown_period" default:"5m"`
}

// GlobalConfig 전역 설정 인스턴스
var GlobalConfig = &AppConfig{}

// Load 설정을 로드합니다.
func Load(configPath string) error {
	options := []config.BindOption{
		config.WithEnv(),
		config.WithPrefix("PCAM"),
		// 구조체 필드가 `wconf:"..."` 태그를 사용하므로 태그명을 유지합니다.
		config.WithTag("wconf"),
	}

	if configPath != "" {
		options = append(options, config.WithFiles(configPath))
	}

	if err := config.Load(GlobalConfig, options...); err != nil {
		return err
	}
	return Validate(GlobalConfig)
}

// Validate checks values that would make monitoring unsafe or unusable.
func Validate(cfg *AppConfig) error {
	if cfg == nil {
		return fmt.Errorf("config must not be nil")
	}
	if cfg.CheckInterval <= 0 {
		return fmt.Errorf("check_interval must be positive")
	}
	if cfg.CPUThreshold < 0 || cfg.CPUThreshold > 100 {
		return fmt.Errorf("cpu_threshold must be between 0 and 100")
	}
	if cfg.MemoryThreshold < 0 || cfg.MemoryThreshold > 100 {
		return fmt.Errorf("memory_threshold must be between 0 and 100")
	}
	if cfg.CooldownPeriod < 0 {
		return fmt.Errorf("cooldown_period must not be negative")
	}
	switch strings.ToLower(cfg.LLMProvider) {
	case "azure", "ollama":
	default:
		return fmt.Errorf("llm_provider must be either azure or ollama")
	}
	return nil
}

// GetDefaultConfigPath 기본 설정 파일 경로를 반환합니다. (~/.config/pcam/config.yaml)
func GetDefaultConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "config.yaml"
	}
	return filepath.Join(home, ".config", "pcam", "config.yaml")
}
