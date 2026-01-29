package server

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/hohice/memself/internal/app"
)

// ServerManager 服务器管理器
type ServerManager struct {
	httpServer *HTTPServer
	mcpServer  *MCPServer
	a2aServer  *A2AServer
	app        *app.App
	wg         sync.WaitGroup
}

// ServerConfig 服务器配置
type ServerConfig struct {
	HTTPAddr string
	MCPAddr  string
	A2AAddr  string
}

// NewServerManager 创建新的服务器管理器
func NewServerManager(appInstance *app.App) *ServerManager {
	return &ServerManager{
		app: appInstance,
	}
}

// StartServers 启动所有服务器
func (sm *ServerManager) StartServers(config ServerConfig) error {
	var err error

	// 启动HTTP服务器
	if config.HTTPAddr != "" {
		sm.httpServer = NewHTTPServer(sm.app, config.HTTPAddr)
		if err = sm.httpServer.Start(); err != nil {
			return fmt.Errorf("failed to start HTTP server: %v", err)
		}
		log.Printf("HTTP server started on %s", config.HTTPAddr)
	}

	// 启动MCP服务器
	if config.MCPAddr != "" {
		sm.mcpServer = NewMCPServer(sm.app, config.MCPAddr)
		if err = sm.mcpServer.Start(); err != nil {
			return fmt.Errorf("failed to start MCP server: %v", err)
		}
		log.Printf("MCP server started on %s", config.MCPAddr)
	}

	// 启动A2A服务器
	if config.A2AAddr != "" {
		sm.a2aServer = NewA2AServer(sm.app, config.A2AAddr)
		if err = sm.a2aServer.Start(); err != nil {
			return fmt.Errorf("failed to start A2A server: %v", err)
		}
		log.Printf("A2A server started on %s", config.A2AAddr)
	}

	return nil
}

// WaitForShutdown 等待服务器关闭信号
func (sm *ServerManager) WaitForShutdown() {
	// 创建通道监听系统中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down servers...")

	// 创建上下文，设置超时时间
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 并发停止所有服务器
	var wg sync.WaitGroup
	
	if sm.httpServer != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := sm.httpServer.Stop(ctx); err != nil {
				log.Printf("HTTP server shutdown error: %v", err)
			} else {
				log.Println("HTTP server stopped")
			}
		}()
	}
	
	if sm.mcpServer != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := sm.mcpServer.Stop(); err != nil {
				log.Printf("MCP server shutdown error: %v", err)
			} else {
				log.Println("MCP server stopped")
			}
		}()
	}
	
	if sm.a2aServer != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := sm.a2aServer.Stop(); err != nil {
				log.Printf("A2A server shutdown error: %v", err)
			} else {
				log.Println("A2A server stopped")
			}
		}()
	}
	
	wg.Wait()
	log.Println("All servers shut down gracefully")
}

// StartServersWithShutdown 启动服务器并等待关闭信号
func (sm *ServerManager) StartServersWithShutdown(config ServerConfig) error {
	if err := sm.StartServers(config); err != nil {
		return err
	}

	sm.WaitForShutdown()
	return nil
}