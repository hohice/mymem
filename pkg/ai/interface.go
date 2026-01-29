package ai

import "context"

// Client AI客户端接口，支持Ollama和OpenAI兼容API
type Client interface {
	// Embed 获取文本嵌入向量
	Embed(ctx context.Context, text string, model string) ([]float32, error)
	
	// Generate 生成文本
	Generate(ctx context.Context, prompt string, model string) (string, error)
	
	// Chat 进行聊天对话
	Chat(ctx context.Context, messages []Message, model string) (string, error)
}

// Message 聊天消息结构
type Message struct {
	Role    string `json:"role"`    // "system", "user", "assistant"
	Content string `json:"content"`
}

// Config AI客户端配置
type Config struct {
	Provider string `json:"provider"` // "ollama", "openai", "openrouter", "anthropic" 等
	BaseURL  string `json:"base_url"`
	APIKey   string `json:"api_key"`
	Timeout  int    `json:"timeout"` // 超时秒数
}