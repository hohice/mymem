package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/hohice/memself/internal/app"
)

// HTTPServer HTTP服务器结构
type HTTPServer struct {
	app      *app.App
	server   *http.Server
	router   *gin.Engine
	addr     string
}

// IngestRequest 添加记忆请求
type IngestRequest struct {
	Text   string   `json:"text" binding:"required"`
	Source string   `json:"source"`
	Tags   []string `json:"tags"`
}

// SearchRequest 搜索请求
type SearchRequest struct {
	Query string `json:"query" binding:"required"`
	TopK  int    `json:"top_k"`
}

// SearchResponse 搜索响应
type SearchResponse struct {
	Results []SearchResult `json:"results"`
}

// SearchResult 搜索结果
type SearchResult struct {
	ID      string  `json:"id"`
	Content string  `json:"content"`
	Score   float32 `json:"score"`
}

// ExportSkillRequest 导出技能请求
type ExportSkillRequest struct {
	SkillID string `json:"skill_id" binding:"required"`
	Format  string `json:"format"`
	Output  string `json:"output"`
}

// ImportSkillRequest 导入技能请求
type ImportSkillRequest struct {
	Input  string `json:"input" binding:"required"`
	Format string `json:"format"`
}

// DeleteMemoryRequest 删除记忆请求
type DeleteMemoryRequest struct {
	ID string `json:"id" binding:"required"`
}

// ListSkillsResponse 列出技能响应
type ListSkillsResponse struct {
	Skills []SkillInfo `json:"skills"`
}

// SkillInfo 技能信息
type SkillInfo struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Keywords []string `json:"keywords"`
}

// NewHTTPServer 创建新的HTTP服务器
func NewHTTPServer(appInstance *app.App, addr string) *HTTPServer {
	gin.SetMode(gin.ReleaseMode) // 生产模式
	router := gin.New()
	
	// 添加CORS中间件
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	router.Use(cors.New(config))

	server := &HTTPServer{
		app:    appInstance,
		router: router,
		addr:   addr,
	}

	server.setupRoutes()
	return server
}

// setupRoutes 设置路由
func (s *HTTPServer) setupRoutes() {
	// 根路径
	s.router.GET("/", s.handleRoot)

	// 记忆相关API
	memoryGroup := s.router.Group("/api/v1/memory")
	{
		memoryGroup.POST("/ingest", s.handleIngest)
		memoryGroup.POST("/search", s.handleSearch)
		memoryGroup.DELETE("/:id", s.handleDeleteMemory) // 删除指定ID的记忆
	}

	// 技能相关API
	skillGroup := s.router.Group("/api/v1/skill")
	{
		skillGroup.GET("", s.handleListSkills)
		skillGroup.POST("/export", s.handleExportSkill)
		skillGroup.POST("/import", s.handleImportSkill)
	}

	// 索引相关API
	indexGroup := s.router.Group("/api/v1/index")
	{
		indexGroup.POST("/rebuild", s.handleRebuildIndex)
	}
}

// handleRoot 根路径处理器
func (s *HTTPServer) handleRoot(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "MemSelf HTTP Server",
		"version": "1.0.0",
		"status":  "running",
	})
}

// handleIngest 处理添加记忆请求
func (s *HTTPServer) handleIngest(c *gin.Context) {
	var req IngestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := s.app.Ingest(context.Background(), req.Text, req.Source, []string{}, req.Tags)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Memory ingested successfully",
		"text":    req.Text,
	})
}

// handleSearch 处理搜索请求
func (s *HTTPServer) handleSearch(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results, err := s.app.Search(context.Background(), req.Query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Search completed",
		"query":   req.Query,
		"results": results,
	})
}

// handleDeleteMemory 处理删除记忆请求
func (s *HTTPServer) handleDeleteMemory(c *gin.Context) {
	memoryID := c.Param("id")
	if memoryID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Memory ID is required"})
		return
	}

	// 这个功能需要在 app 中实现
	c.JSON(http.StatusNotImplemented, gin.H{"error": "DeleteMemory is not implemented in the app"})
}

// handleListSkills 处理列出技能请求
func (s *HTTPServer) handleListSkills(c *gin.Context) {
	// 这个功能需要在 app 中实现
	c.JSON(http.StatusNotImplemented, gin.H{"error": "ListSkills is not implemented in the app"})
}

// handleExportSkill 处理导出技能请求
func (s *HTTPServer) handleExportSkill(c *gin.Context) {
	var req ExportSkillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 这个功能需要在 app 中实现
	c.JSON(http.StatusNotImplemented, gin.H{"error": "ExportSkill is not implemented in the app"})
}

// handleImportSkill 处理导入技能请求
func (s *HTTPServer) handleImportSkill(c *gin.Context) {
	var req ImportSkillRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 这个功能需要在 app 中实现
	c.JSON(http.StatusNotImplemented, gin.H{"error": "ImportSkill is not implemented in the app"})
}

// handleRebuildIndex 处理重建索引请求
func (s *HTTPServer) handleRebuildIndex(c *gin.Context) {
	// 这个功能需要在 app 中实现
	c.JSON(http.StatusNotImplemented, gin.H{"error": "RebuildIndex is not implemented in the app"})
}

// Start 启动HTTP服务器
func (s *HTTPServer) Start() error {
	s.server = &http.Server{
		Addr:    s.addr,
		Handler: s.router,
	}

	log.Printf("Starting HTTP server on %s", s.addr)

	// 在 goroutine 中启动服务器
	go func() {
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	return nil
}

// Stop 停止HTTP服务器
func (s *HTTPServer) Stop(ctx context.Context) error {
	if s.server != nil {
		return s.server.Shutdown(ctx)
	}
	return nil
}

// WaitWithSignal 等待信号并优雅关闭
func (s *HTTPServer) WaitWithSignal() {
	// 创建通道监听系统中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// 创建上下文，设置超时时间
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 关闭服务器
	if err := s.Stop(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	} else {
		log.Println("Server exited gracefully")
	}
}