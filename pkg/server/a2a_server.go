package server

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/hohice/memself/internal/app"
)

// A2AServer A2A (Agent-to-Agent) 服务器结构
type A2AServer struct {
	app      *app.App
	listener net.Listener
	addr     string
}

// A2AMessage A2A消息结构
type A2AMessage struct {
	Type      string      `json:"type"`
	ID        string      `json:"id"`
	Timestamp int64       `json:"timestamp"`
	From      string      `json:"from"`
	To        string      `json:"to"`
	Action    string      `json:"action"`
	Payload   interface{} `json:"payload"`
}

// A2AResponse A2A响应结构
type A2AResponse struct {
	Type      string      `json:"type"`
	ID        string      `json:"id"`
	Timestamp int64       `json:"timestamp"`
	From      string      `json:"from"`
	To        string      `json:"to"`
	Status    string      `json:"status"`
	Payload   interface{} `json:"payload"`
}

// A2AError A2A错误结构
type A2AError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// IngestPayload 添加记忆载荷
type IngestPayload struct {
	Text   string   `json:"text"`
	Source string   `json:"source"`
	Tags   []string `json:"tags"`
}

// SearchPayload 搜索载荷
type SearchPayload struct {
	Query string `json:"query"`
	TopK  int    `json:"top_k"`
}

// ExportSkillPayload 导出技能载荷
type ExportSkillPayload struct {
	SkillID string `json:"skill_id"`
	Format  string `json:"format"`
	Output  string `json:"output"`
}

// ImportSkillPayload 导入技能载荷
type ImportSkillPayload struct {
	Input  string `json:"input"`
	Format string `json:"format"`
}

// DeleteMemoryPayload 删除记忆载荷
type DeleteMemoryPayload struct {
	ID string `json:"id"`
}

// NewA2AServer 创建新的A2A服务器
func NewA2AServer(appInstance *app.App, addr string) *A2AServer {
	return &A2AServer{
		app:  appInstance,
		addr: addr,
	}
}

// handleRequest 处理A2A请求
func (s *A2AServer) handleRequest(msg A2AMessage) A2AResponse {
	response := A2AResponse{
		Type:      "response",
		ID:        msg.ID,
		Timestamp: time.Now().Unix(),
		From:      "memself-a2a-server",
		To:        msg.From,
	}

	switch msg.Action {
	case "ingest":
		payload, ok := msg.Payload.(map[string]interface{})
		if !ok {
			response.Status = "error"
			response.Payload = A2AError{
				Code:    "INVALID_PAYLOAD",
				Message: "Invalid payload format",
			}
			return response
		}

		// 将 interface{} 转换为具体类型
		text, _ := payload["text"].(string)
		source, _ := payload["source"].(string)
		
		// 处理 tags 数组
		tags := []string{}
		if tagsInterface, ok := payload["tags"]; ok {
			if tagsArray, ok := tagsInterface.([]interface{}); ok {
				for _, tagInterface := range tagsArray {
					if tagStr, ok := tagInterface.(string); ok {
						tags = append(tags, tagStr)
					}
				}
			}
		}

		err := s.app.Ingest(context.Background(), text, source, []string{}, tags)
		if err != nil {
			response.Status = "error"
			response.Payload = A2AError{
				Code:    "INGEST_FAILED",
				Message: fmt.Sprintf("Failed to ingest: %v", err),
			}
		} else {
			response.Status = "success"
			response.Payload = map[string]interface{}{
				"message": "Memory ingested successfully",
				"text":    text,
			}
		}
	
	case "search":
		payload, ok := msg.Payload.(map[string]interface{})
		if !ok {
			response.Status = "error"
			response.Payload = A2AError{
				Code:    "INVALID_PAYLOAD",
				Message: "Invalid payload format",
			}
			return response
		}

		query, _ := payload["query"].(string)
		topKFloat, _ := payload["top_k"].(float64)
		topK := int(topKFloat)
		if topK <= 0 {
			topK = 10
		}

		results, err := s.app.Search(context.Background(), query)
		if err != nil {
			response.Status = "error"
			response.Payload = A2AError{
				Code:    "SEARCH_FAILED",
				Message: fmt.Sprintf("Failed to search: %v", err),
			}
		} else {
			response.Status = "success"
			response.Payload = map[string]interface{}{
				"results": results,
				"query":   query,
			}
		}
	
	case "delete_memory":
		// 这个功能需要在 app 中实现，暂时跳过
		response.Status = "error"
		response.Payload = A2AError{
			Code:    "NOT_IMPLEMENTED",
			Message: "DeleteMemory is not implemented in the app",
		}
	
	case "list_skills":
		// 这个功能需要在 app 中实现，暂时跳过
		response.Status = "error"
		response.Payload = A2AError{
			Code:    "NOT_IMPLEMENTED",
			Message: "ListSkills is not implemented in the app",
		}
	
	case "export_skill":
		// 这个功能需要在 app 中实现，暂时跳过
		response.Status = "error"
		response.Payload = A2AError{
			Code:    "NOT_IMPLEMENTED",
			Message: "ExportSkill is not implemented in the app",
		}
	
	case "import_skill":
		// 这个功能需要在 app 中实现，暂时跳过
		response.Status = "error"
		response.Payload = A2AError{
			Code:    "NOT_IMPLEMENTED",
			Message: "ImportSkill is not implemented in the app",
		}
	
	case "rebuild_index":
		// 这个功能需要在 app 中实现，暂时跳过
		response.Status = "error"
		response.Payload = A2AError{
			Code:    "NOT_IMPLEMENTED",
			Message: "RebuildIndex is not implemented in the app",
		}
	
	default:
		response.Status = "error"
		response.Payload = A2AError{
			Code:    "UNKNOWN_ACTION",
			Message: fmt.Sprintf("Unknown action: %s", msg.Action),
		}
	}

	return response
}

// Start 启动A2A服务器
func (s *A2AServer) Start() error {
	var err error
	s.listener, err = net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("failed to start A2A server: %v", err)
	}

	log.Printf("Starting A2A server on %s", s.addr)

	// 在goroutine中接受连接
	go func() {
		for {
			conn, err := s.listener.Accept()
			if err != nil {
				select {
				case <-s.getContext().Done():
					// 服务器正在关闭
					return
				default:
					log.Printf("Error accepting connection: %v", err)
					continue
				}
			}

			// 为每个连接启动处理协程
			go s.handleConnection(conn)
		}
	}()

	return nil
}

// getContext 创建服务器上下文
func (s *A2AServer) getContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	
	// 监听系统信号以取消上下文
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		cancel()
	}()

	return ctx
}

// handleConnection 处理单个TCP连接
func (s *A2AServer) handleConnection(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// 解析消息
		var msg A2AMessage
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			// 发送错误响应
			errorResponse := A2AResponse{
				Type:      "response",
				ID:        "",
				Timestamp: time.Now().Unix(),
				From:      "memself-a2a-server",
				To:        "",
				Status:    "error",
				Payload: A2AError{
					Code:    "PARSE_ERROR",
					Message: fmt.Sprintf("Parse error: %v", err),
				},
			}
			
			s.sendResponse(conn, errorResponse)
			continue
		}

		// 处理请求
		response := s.handleRequest(msg)
		s.sendResponse(conn, response)
	}

	if err := scanner.Err(); err != nil && err != io.EOF {
		log.Printf("Error reading from connection: %v", err)
	}
}

// sendResponse 发送响应到连接
func (s *A2AServer) sendResponse(conn net.Conn, response A2AResponse) {
	responseBytes, err := json.Marshal(response)
	if err != nil {
		log.Printf("Error marshaling response: %v", err)
		return
	}

	_, err = conn.Write(append(responseBytes, '\n'))
	if err != nil {
		log.Printf("Error writing response: %v", err)
	}
}

// Stop 停止A2A服务器
func (s *A2AServer) Stop() error {
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

// WaitWithSignal 等待信号并优雅关闭
func (s *A2AServer) WaitWithSignal() {
	// 创建通道监听系统中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down A2A server...")

	// 关闭服务器
	if err := s.Stop(); err != nil {
		log.Printf("A2A server shutdown error: %v", err)
	} else {
		log.Println("A2A server exited gracefully")
	}
}