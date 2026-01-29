package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

// OpenAIClient OpenAI兼容API客户端实现
type OpenAIClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// OpenAIEmbedRequest 嵌入请求
type OpenAIEmbedRequest struct {
	Model string      `json:"model"`
	Input interface{} `json:"input"` // 可以是字符串或字符串数组
}

// OpenAIEmbedResponse 嵌入响应
type OpenAIEmbedResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
		Index     int       `json:"index"`
		Object    string    `json:"object"`
	} `json:"data"`
	Model string `json:"model"`
	Object string `json:"object"`
	Usage struct {
		PromptTokens int `json:"prompt_tokens"`
		TotalTokens  int `json:"total_tokens"`
	} `json:"usage"`
}

// OpenAIGenerateRequest 生成请求（通过chat接口实现）
type OpenAIGenerateRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// OpenAIChatRequest 聊天请求
type OpenAIChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

// OpenAIChatResponse 聊天响应
type OpenAIChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int     `json:"index"`
		Message Message `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// NewOpenAIClient 创建新的OpenAI兼容客户端
func NewOpenAIClient(apiKey, baseURL string) *OpenAIClient {
	return &OpenAIClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 120 * time.Second, // 2分钟超时
		},
	}
}

// Embed 获取文本嵌入向量
func (c *OpenAIClient) Embed(ctx context.Context, text string, model string) ([]float32, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}
	
	if model == "" {
		model = "text-embedding-ada-002" // 默认模型
	}
	
	reqBody := OpenAIEmbedRequest{
		Model: model,
		Input: text, // 可以是单个字符串
	}
	
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Error().Err(err).Str("model", model).Msg("Failed to marshal embed request")
		return nil, err
	}
	
	url := c.baseURL + "/embeddings"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error().Err(err).Str("url", url).Msg("Failed to create embed request")
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Error().Err(err).Str("url", url).Msg("Failed to send embed request")
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Error().Int("status", resp.StatusCode).Str("body", string(body)).Msg("Embed request failed")
		return nil, fmt.Errorf("openai embed request failed with status: %d, body: %s", resp.StatusCode, string(body))
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to read embed response body")
		return nil, err
	}
	
	var embedResp OpenAIEmbedResponse
	err = json.Unmarshal(body, &embedResp)
	if err != nil {
		log.Error().Err(err).Str("body", string(body)).Msg("Failed to unmarshal embed response")
		return nil, err
	}
	
	if len(embedResp.Data) == 0 {
		return nil, fmt.Errorf("no embeddings returned")
	}
	
	return embedResp.Data[0].Embedding, nil
}

// Generate 生成文本（通过chat接口实现）
func (c *OpenAIClient) Generate(ctx context.Context, prompt string, model string) (string, error) {
	if prompt == "" {
		return "", fmt.Errorf("prompt cannot be empty")
	}
	
	if model == "" {
		model = "gpt-3.5-turbo" // 默认模型
	}
	
	// 使用chat接口来实现generate功能
	messages := []Message{
		{Role: "user", Content: prompt},
	}
	
	return c.Chat(ctx, messages, model)
}

// Chat 进行聊天对话
func (c *OpenAIClient) Chat(ctx context.Context, messages []Message, model string) (string, error) {
	if len(messages) == 0 {
		return "", fmt.Errorf("messages cannot be empty")
	}
	
	if model == "" {
		model = "gpt-3.5-turbo" // 默认模型
	}
	
	reqBody := OpenAIChatRequest{
		Model:    model,
		Messages: messages,
	}
	
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Error().Err(err).Str("model", model).Msg("Failed to marshal chat request")
		return "", err
	}
	
	url := c.baseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error().Err(err).Str("url", url).Msg("Failed to create chat request")
		return "", err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Error().Err(err).Str("url", url).Msg("Failed to send chat request")
		return "", err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Error().Int("status", resp.StatusCode).Str("body", string(body)).Msg("Chat request failed")
		return "", fmt.Errorf("openai chat request failed with status: %d, body: %s", resp.StatusCode, string(body))
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to read chat response body")
		return "", err
	}
	
	var chatResp OpenAIChatResponse
	err = json.Unmarshal(body, &chatResp)
	if err != nil {
		log.Error().Err(err).Str("body", string(body)).Msg("Failed to unmarshal chat response")
		return "", err
	}
	
	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no choices returned in response")
	}
	
	return chatResp.Choices[0].Message.Content, nil
}