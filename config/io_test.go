package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriteConfigCreatesFile(t *testing.T) {
	unsetEnv(t)

	// GlobalConfig에 테스트 값 반영 후 임시 파일로 저장
	prev := *GlobalConfig
	t.Cleanup(func() { *GlobalConfig = prev })

	GlobalConfig.CheckInterval = 5 * time.Second
	GlobalConfig.CPUThreshold = 80.0
	GlobalConfig.LLMProvider = "ollama"

	path := filepath.Join(t.TempDir(), "sub", "config.yaml")
	if err := WriteConfig(path); err != nil {
		t.Fatalf("WriteConfig() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read written config: %v", err)
	}
	content := string(data)

	for _, want := range []string{
		"check_interval: 5s",
		"cpu_threshold: 80",
		"llm_provider: ollama",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("written config missing %q, got:\n%s", want, content)
		}
	}
}

func TestSetConfigString(t *testing.T) {
	unsetEnv(t)

	if err := SetConfig("llm_provider", "ollama"); err != nil {
		t.Fatalf("SetConfig() error = %v", err)
	}
	if GlobalConfig.LLMProvider != "ollama" {
		t.Errorf("LLMProvider = %q, want ollama", GlobalConfig.LLMProvider)
	}
}

func TestSetConfigFloat(t *testing.T) {
	unsetEnv(t)

	if err := SetConfig("cpu_threshold", "75.5"); err != nil {
		t.Fatalf("SetConfig() error = %v", err)
	}
	if GlobalConfig.CPUThreshold != 75.5 {
		t.Errorf("CPUThreshold = %v, want 75.5", GlobalConfig.CPUThreshold)
	}
}

func TestSetConfigDuration(t *testing.T) {
	unsetEnv(t)

	if err := SetConfig("cooldown_period", "3m"); err != nil {
		t.Fatalf("SetConfig() error = %v", err)
	}
	if GlobalConfig.CooldownPeriod != 3*time.Minute {
		t.Errorf("CooldownPeriod = %v, want 3m", GlobalConfig.CooldownPeriod)
	}
}

func TestSetConfigInvalidValue(t *testing.T) {
	unsetEnv(t)

	if err := SetConfig("cpu_threshold", "not-a-number"); err == nil {
		t.Fatal("SetConfig() with invalid float value: expected error")
	}
}

func TestSetConfigUnknownKey(t *testing.T) {
	unsetEnv(t)

	if err := SetConfig("no_such_key", "x"); err == nil {
		t.Fatal("SetConfig() with unknown key: expected error")
	}
}

func TestDumpConfigRedactsSecrets(t *testing.T) {
	prev := *GlobalConfig
	t.Cleanup(func() { *GlobalConfig = prev })

	GlobalConfig.AzureOpenAIKey = "super-secret"
	GlobalConfig.BotToken = "bot-secret"

	got, err := DumpConfig()
	if err != nil {
		t.Fatalf("DumpConfig() error = %v", err)
	}
	if strings.Contains(got, "super-secret") || strings.Contains(got, "bot-secret") {
		t.Fatalf("DumpConfig() exposed a secret: %s", got)
	}
	if strings.Count(got, "[REDACTED]") != 2 {
		t.Errorf("DumpConfig() redaction count = %d, want 2", strings.Count(got, "[REDACTED]"))
	}
}

func TestSetConfigRejectsUnsafeValue(t *testing.T) {
	prev := *GlobalConfig
	t.Cleanup(func() { *GlobalConfig = prev })

	GlobalConfig.CPUThreshold = 80
	if err := SetConfig("cpu_threshold", "101"); err == nil {
		t.Fatal("SetConfig() accepted CPU threshold above 100")
	}
	if GlobalConfig.CPUThreshold != 80 {
		t.Fatalf("SetConfig() changed value after rejection: got %v, want 80", GlobalConfig.CPUThreshold)
	}
}
