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

	"github.com/hohice/memself/internal/app"
)

// MCPServer MCP服务器结构
type MCPServer struct {
	app      *app.App
	listener net.Listener
	addr     string
}

// MCPRequest MCP请求结构
type MCPRequest struct {
	Method   string          `json:"method"`
	Params   json.RawMessage `json:"params,omitempty"`
	ID       string          `json:"id,omitempty"`
	Version  string          `json:"version,omitempty"`
}

// MCPResponse MCP响应结构
type MCPResponse struct {
	Result   interface{} `json:"result,omitempty"`
	Error    *MCPError   `json:"error,omitempty"`
	ID       string      `json:"id,omitempty"`
	Version  string      `json:"version,omitempty"`
}

// MCPError MCP错误结构
type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// IngestParams 添加记忆参数
type IngestParams struct {
	Text   string   `json:"text"`
	Source string   `json:"source"`
	Tags   []string `json:"tags"`
}

// SearchParams 搜索参数
type SearchParams struct {
	Query string `json:"query"`
	TopK  int    `json:"top_k"`
}

// ExportSkillParams 导出技能参数
type ExportSkillParams struct {
	SkillID string `json:"skill_id"`
	Format  string `json:"format"`
	Output  string `json:"output"`
}

// ImportSkillParams 导入技能参数
type ImportSkillParams struct {
	Input  string `json:"input"`
	Format string `json:"format"`
}

// DeleteMemoryParams 删除记忆参数
type DeleteMemoryParams struct {
	ID string `json:"id"`
}

// NewMCPServer 创建新的MCP服务器
func NewMCPServer(appInstance *app.App, addr string) *MCPServer {
	return &MCPServer{
		app:  appInstance,
		addr: addr,
	}
}

// handleRequest 处理单个MCP请求
func (s *MCPServer) handleRequest(request MCPRequest) MCPResponse {
	switch request.Method {
	case "memself/ingest":
		var params IngestParams
		if err := json.Unmarshal(request.Params, &params); err != nil {
			return MCPResponse{
				Error: &MCPError{
					Code:    -32602,
					Message: fmt.Sprintf("Invalid params: %v", err),
				},
				ID: request.ID,
			}
		}
		
		err := s.app.Ingest(context.Background(), params.Text, params.Source, []string{}, params.Tags)
		if err != nil {
			return MCPResponse{
				Error: &MCPError{
					Code:    -32603,
					Message: fmt.Sprintf("Failed to ingest: %v", err),
				},
				ID: request.ID,
			}
		}
		
		return MCPResponse{
			Result:  map[string]interface{}{"success": true, "message": "Memory ingested successfully"},
			ID:      request.ID,
		}
	
	case "memself/search":
		var params SearchParams
		if err := json.Unmarshal(request.Params, &params); err != nil {
			return MCPResponse{
				Error: &MCPError{
					Code:    -32602,
					Message: fmt.Sprintf("Invalid params: %v", err),
				},
				ID: request.ID,
			}
		}
		
		results, err := s.app.Search(context.Background(), params.Query)
		if err != nil {
			return MCPResponse{
				Error: &MCPError{
					Code:    -32603,
					Message: fmt.Sprintf("Failed to search: %v", err),
				},
				ID: request.ID,
			}
		}
		
		return MCPResponse{
			Result: map[string]interface{}{"results": results},
			ID:     request.ID,
		}
	
	case "memself/delete_memory":
		// 这个功能需要在 app 中实现
		return MCPResponse{
			Error: &MCPError{
				Code:    -32603,
				Message: "DeleteMemory is not implemented in the app",
			},
			ID: request.ID,
		}
	
	case "memself/list_skills":
		// 这个功能需要在 app 中实现
		return MCPResponse{
			Error: &MCPError{
				Code:    -32603,
				Message: "ListSkills is not implemented in the app",
			},
			ID: request.ID,
		}
	
	case "memself/export_skill":
		// 这个功能需要在 app 中实现
		return MCPResponse{
			Error: &MCPError{
				Code:    -32603,
				Message: "ExportSkill is not implemented in the app",
			},
			ID: request.ID,
		}
	
	case "memself/import_skill":
		// 这个功能需要在 app 中实现
		return MCPResponse{
			Error: &MCPError{
				Code:    -32603,
				Message: "ImportSkill is not implemented in the app",
			},
			ID: request.ID,
		}
	
	case "memself/rebuild_index":
		// 这个功能需要在 app 中实现
		return MCPResponse{
			Error: &MCPError{
				Code:    -32603,
				Message: "RebuildIndex is not implemented in the app",
			},
			ID: request.ID,
		}
	
	default:
		return MCPResponse{
			Error: &MCPError{
				Code:    -32601,
				Message: fmt.Sprintf("Method not found: %s", request.Method),
			},
			ID: request.ID,
		}
	}
}

// Start 启动MCP服务器
func (s *MCPServer) Start() error {
	var err error
	s.listener, err = net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("failed to start MCP server: %v", err)
	}

	log.Printf("Starting MCP server on %s", s.addr)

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
func (s *MCPServer) getContext() context.Context {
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
func (s *MCPServer) handleConnection(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// 解析请求
		var request MCPRequest
		if err := json.Unmarshal([]byte(line), &request); err != nil {
			// 发送错误响应
			response := MCPResponse{
				Error: &MCPError{
					Code:    -32700,
					Message: fmt.Sprintf("Parse error: %v", err),
				},
			}
			s.sendResponse(conn, response)
			continue
		}

		// 处理请求
		response := s.handleRequest(request)
		s.sendResponse(conn, response)
	}

	if err := scanner.Err(); err != nil && err != io.EOF {
		log.Printf("Error reading from connection: %v", err)
	}
}

// sendResponse 发送响应到连接
func (s *MCPServer) sendResponse(conn net.Conn, response MCPResponse) {
	response.Version = "1.0"
	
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

// Stop 停止MCP服务器
func (s *MCPServer) Stop() error {
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

// WaitWithSignal 等待信号并优雅关闭
func (s *MCPServer) WaitWithSignal() {
	// 创建通道监听系统中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down MCP server...")

	// 关闭服务器
	if err := s.Stop(); err != nil {
		log.Printf("MCP server shutdown error: %v", err)
	} else {
		log.Println("MCP server exited gracefully")
	}
}