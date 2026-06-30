package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type LLMConfig struct {
	Provider  string `json:"provider"`
	APIKey    string `json:"api_key"`
	BaseURL   string `json:"base_url"`
	Model     string `json:"model"`
	MaxTokens int    `json:"max_tokens"`
}

type Config struct {
	Schedule        string             `json:"schedule"`
	ArticlesPerDay  int                `json:"articles_per_day"`
	OutputDir       string             `json:"output_dir"`
	HistoryFile     string             `json:"history_file"`
	PromptsDir      string             `json:"prompts_dir"`
	FallbackTopics  string             `json:"fallback_topics"`
	LLM             LLMConfig          `json:"llm"`
	Categories      []string           `json:"categories"`
	CategoryWeights map[string]float64 `json:"category_weights"`
	DedupeDays      int                `json:"dedupe_days"`
	Diversity       bool               `json:"diversity"`
}

func Default() *Config {
	return &Config{
		Schedule:       "0 8 * * *",
		ArticlesPerDay: 3,
		OutputDir:      "./articles",
		HistoryFile:    "./data/history.json",
		PromptsDir:     "./prompts",
		FallbackTopics: "./topics/fallback.json",
		DedupeDays:     30,
		Diversity:      true,
		Categories:     []string{"go", "linux", "server", "storage", "web3", "github", "it"},
		CategoryWeights: map[string]float64{
			"go": 1.2, "linux": 1.1, "server": 1.0, "storage": 1.0,
			"web3": 1.15, "github": 1.0, "it": 0.9,
		},
		LLM: LLMConfig{
			Provider:  "deepseek",
			Model:     "deepseek-chat",
			MaxTokens: 4096,
		},
	}
}

func Load(path string) (*Config, error) {
	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			applyEnv(cfg)
			applyProviderDefaults(&cfg.LLM)
			return cfg, nil
		}
		return nil, fmt.Errorf("read config: %w", err)
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	applyEnv(cfg)
	applyProviderDefaults(&cfg.LLM)
	return cfg, nil
}

func applyEnv(cfg *Config) {
	if cfg.LLM.APIKey == "" {
		cfg.LLM.APIKey = os.Getenv("LLM_API_KEY")
	}
	if cfg.LLM.APIKey == "" {
		cfg.LLM.APIKey = os.Getenv("AUTODOC_LLM_API_KEY")
	}
}

func applyProviderDefaults(llm *LLMConfig) {
	if llm.BaseURL != "" {
		return
	}
	switch strings.ToLower(llm.Provider) {
	case "openai":
		llm.BaseURL = "https://api.openai.com/v1"
		if llm.Model == "" || llm.Model == "deepseek-chat" {
			llm.Model = "gpt-4o-mini"
		}
	case "qwen":
		llm.BaseURL = "https://dashscope.aliyuncs.com/compatible-mode/v1"
		if llm.Model == "" || llm.Model == "deepseek-chat" {
			llm.Model = "qwen-plus"
		}
	default:
		llm.BaseURL = "https://api.deepseek.com/v1"
		if llm.Model == "" {
			llm.Model = "deepseek-chat"
		}
	}
}
