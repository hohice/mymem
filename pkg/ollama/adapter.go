package ollama

import (
	"context"
	"github.com/hohice/memself/pkg/ai"
)

// Adapter 适配器，将新的AI接口转换为旧的ollama接口
type Adapter struct {
	client ai.Client
}

// NewAdapter 创建适配器
func NewAdapter(client ai.Client) *Adapter {
	return &Adapter{
		client: client,
	}
}

// Embed 获取文本嵌入向量
func (a *Adapter) Embed(ctx context.Context, text string, model string) ([]float32, error) {
	return a.client.Embed(ctx, text, model)
}

// Generate 使用模型生成文本
func (a *Adapter) Generate(ctx context.Context, prompt string, model string) (string, error) {
	return a.client.Generate(ctx, prompt, model)
}

// Chat 进行聊天对话
func (a *Adapter) Chat(ctx context.Context, messages []ai.Message, model string) (string, error) {
	return a.client.Chat(ctx, messages, model)
}

// GetClient 返回底层AI客户端
func (a *Adapter) GetClient() ai.Client {
	return a.client
}