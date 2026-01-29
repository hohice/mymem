package ai

import (
	"fmt"
)

const (
	ProviderOllama = "ollama"
	ProviderOpenAI = "openai"
	ProviderOpenRouter = "openrouter"
	ProviderAnthropic = "anthropic"
)

// NewClient 根据配置创建AI客户端
func NewClient(config Config) (Client, error) {
	switch config.Provider {
	case ProviderOllama:
		return NewOllamaClient(config.BaseURL), nil
	case ProviderOpenAI, ProviderOpenRouter:
		if config.APIKey == "" {
			return nil, fmt.Errorf("API key is required for provider: %s", config.Provider)
		}
		return NewOpenAIClient(config.APIKey, config.BaseURL), nil
	case ProviderAnthropic:
		// Anthropic 可能需要单独的实现
		return NewOpenAIClient(config.APIKey, config.BaseURL), nil // 使用类似OpenAI的接口
	default:
		return nil, fmt.Errorf("unsupported provider: %s", config.Provider)
	}
}

// ValidateConfig 验证配置是否有效
func ValidateConfig(config Config) error {
	if config.Provider == "" {
		return fmt.Errorf("provider cannot be empty")
	}
	
	if config.BaseURL == "" {
		return fmt.Errorf("base URL cannot be empty")
	}
	
	// 检查需要API密钥的提供商
	switch config.Provider {
	case ProviderOpenAI, ProviderOpenRouter, ProviderAnthropic:
		if config.APIKey == "" {
			return fmt.Errorf("API key is required for provider: %s", config.Provider)
		}
	}
	
	return nil
}