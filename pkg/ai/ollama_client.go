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

// OllamaClient Ollama客户端实现
type OllamaClient struct {
	baseURL    string
	httpClient *http.Client
}

// OllamaEmbedRequest 嵌入请求
type OllamaEmbedRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

// OllamaEmbedResponse 嵌入响应
type OllamaEmbedResponse struct {
	Embedding []float32 `json:"embedding"`
}

// OllamaGenerateRequest 生成请求
type OllamaGenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// OllamaGenerateResponse 生成响应
type OllamaGenerateResponse struct {
	Response string `json:"response"`
}

// OllamaChatRequest 聊天请求
type OllamaChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

// OllamaChatResponse 聊天响应
type OllamaChatResponse struct {
	Message Message `json:"message"`
}

const (
	embedEndpoint   = "/api/embeddings"
	generateEndpoint = "/api/generate"
	chatEndpoint    = "/api/chat"
)

// NewOllamaClient 创建新的Ollama客户端
func NewOllamaClient(baseURL string) *OllamaClient {
	return &OllamaClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 120 * time.Second, // 2分钟超时
		},
	}
}

// Embed 获取文本嵌入向量
func (c *OllamaClient) Embed(ctx context.Context, text string, model string) ([]float32, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}
	
	if model == "" {
		model = "nomic-embed-text" // 默认模型
	}
	
	reqBody := OllamaEmbedRequest{
		Model:  model,
		Prompt: text,
	}
	
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Error().Err(err).Str("model", model).Msg("Failed to marshal embed request")
		return nil, err
	}
	
	url := c.baseURL + embedEndpoint
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error().Err(err).Str("url", url).Msg("Failed to create embed request")
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Error().Err(err).Str("url", url).Msg("Failed to send embed request")
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Error().Int("status", resp.StatusCode).Str("body", string(body)).Msg("Embed request failed")
		return nil, fmt.Errorf("ollama embed request failed with status: %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to read embed response body")
		return nil, err
	}
	
	var embedResp OllamaEmbedResponse
	err = json.Unmarshal(body, &embedResp)
	if err != nil {
		log.Error().Err(err).Str("body", string(body)).Msg("Failed to unmarshal embed response")
		return nil, err
	}
	
	return embedResp.Embedding, nil
}

// Generate 生成文本
func (c *OllamaClient) Generate(ctx context.Context, prompt string, model string) (string, error) {
	if prompt == "" {
		return "", fmt.Errorf("prompt cannot be empty")
	}
	
	if model == "" {
		model = "llama3.2" // 默认模型
	}
	
	reqBody := OllamaGenerateRequest{
		Model:  model,
		Prompt: prompt,
		Stream: false, // 非流式响应
	}
	
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Error().Err(err).Str("model", model).Msg("Failed to marshal generate request")
		return "", err
	}
	
	url := c.baseURL + generateEndpoint
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error().Err(err).Str("url", url).Msg("Failed to create generate request")
		return "", err
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Error().Err(err).Str("url", url).Msg("Failed to send generate request")
		return "", err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Error().Int("status", resp.StatusCode).Str("body", string(body)).Msg("Generate request failed")
		return "", fmt.Errorf("ollama generate request failed with status: %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to read generate response body")
		return "", err
	}
	
	var genResp OllamaGenerateResponse
	err = json.Unmarshal(body, &genResp)
	if err != nil {
		log.Error().Err(err).Str("body", string(body)).Msg("Failed to unmarshal generate response")
		return "", err
	}
	
	return genResp.Response, nil
}

// Chat 进行聊天对话
func (c *OllamaClient) Chat(ctx context.Context, messages []Message, model string) (string, error) {
	if len(messages) == 0 {
		return "", fmt.Errorf("messages cannot be empty")
	}
	
	if model == "" {
		model = "llama3.2" // 默认模型
	}
	
	reqBody := OllamaChatRequest{
		Model:    model,
		Messages: messages,
		Stream:   false, // 非流式响应
	}
	
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Error().Err(err).Str("model", model).Msg("Failed to marshal chat request")
		return "", err
	}
	
	url := c.baseURL + chatEndpoint
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error().Err(err).Str("url", url).Msg("Failed to create chat request")
		return "", err
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Error().Err(err).Str("url", url).Msg("Failed to send chat request")
		return "", err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Error().Int("status", resp.StatusCode).Str("body", string(body)).Msg("Chat request failed")
		return "", fmt.Errorf("ollama chat request failed with status: %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to read chat response body")
		return "", err
	}
	
	var chatResp OllamaChatResponse
	err = json.Unmarshal(body, &chatResp)
	if err != nil {
		log.Error().Err(err).Str("body", string(body)).Msg("Failed to unmarshal chat response")
		return "", err
	}
	
	return chatResp.Message.Content, nil
}