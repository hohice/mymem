package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	ollamaBaseURL    = "http://localhost:11434"
	embedEndpoint    = "/api/embeddings"
	generateEndpoint = "/api/generate"
)

// Client Ollama客户端
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// EmbedRequest embeddings API请求结构
type EmbedRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

// EmbedResponse embeddings API响应结构
type EmbedResponse struct {
	Embedding []float32 `json:"embedding"`
}

// GenerateRequest generate API请求结构
type GenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// GenerateResponse generate API响应结构
type GenerateResponse struct {
	Response string `json:"response"`
	Model    string `json:"model"`
}

// NewClient 创建新的Ollama客户端
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
		baseURL: ollamaBaseURL,
	}
}

// Embed 获取文本嵌入向量
func (c *Client) Embed(ctx context.Context, text string, model string) ([]float32, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	if model == "" {
		model = "nomic-embed-text" // 默认模型
	}

	reqBody := EmbedRequest{
		Model:  model,
		Prompt: text,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := c.baseURL + embedEndpoint
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama embed request failed with status: %d, body: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var embedResp EmbedResponse
	err = json.Unmarshal(body, &embedResp)
	if err != nil {
		return nil, err
	}

	return embedResp.Embedding, nil
}

// Generate 使用模型生成文本
func (c *Client) Generate(ctx context.Context, prompt string, model string) (string, error) {
	if prompt == "" {
		return "", fmt.Errorf("prompt cannot be empty")
	}

	if model == "" {
		model = "llama3.2" // 默认模型
	}

	reqBody := GenerateRequest{
		Model:  model,
		Prompt: prompt,
		Stream: false, // 我们不需要流式响应
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	url := c.baseURL + generateEndpoint
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama generate request failed with status: %d, body: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var genResp GenerateResponse
	err = json.Unmarshal(body, &genResp)
	if err != nil {
		return "", err
	}

	return genResp.Response, nil
}
