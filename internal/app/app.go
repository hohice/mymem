package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/hohice/memself/internal/config"
	"github.com/hohice/memself/internal/encoding"
	"github.com/hohice/memself/internal/retrieval"
	"github.com/hohice/memself/internal/skill"
	"github.com/hohice/memself/internal/storage/filestore"
	"github.com/hohice/memself/internal/tree"
	"github.com/hohice/memself/pkg/ai"
	"github.com/hohice/memself/pkg/memory"
	"github.com/hohice/memself/pkg/ollama"
	"github.com/hohice/memself/pkg/skillformat"
	"github.com/hohice/memself/pkg/vector"
)

// App 应用程序主结构
type App struct {
	cfg                    *config.Config
	aiClient               ai.Client
	memoryStore            *filestore.MemoryStore
	memoryManager          *memory.FileManager
	skillStore             *filestore.SkillStore
	treeStore              *filestore.TreeStore
	vectorStore            *vector.Store
	treeManager            *tree.Manager
	skillManager           *skill.Manager
	encoder                *encoding.Encoder
	formatter              *skillformat.Formatter
	contextEngineeringMgr  *retrieval.ContextEngineeringManager
}

// SearchResult 搜索结果结构
type SearchResult struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Keywords []string `json:"keywords"`
}

// NewApp 创建新的应用程序实例
func NewApp() (*App, error) {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("error loading config: %w", err)
	}

	// 验证路径
	err = cfg.ValidatePaths()
	if err != nil {
		return nil, fmt.Errorf("error validating paths: %w", err)
	}

	// 初始化AI客户端配置
	aiConfig := ai.Config{
		Provider: cfg.AIProvider,
		BaseURL:  cfg.AIBaseURL,
		APIKey:   cfg.AIKey,
		Timeout:  cfg.AITimeout,
	}

	// 验证配置
	err = ai.ValidateConfig(aiConfig)
	if err != nil {
		return nil, fmt.Errorf("error validating AI config: %w", err)
	}

	// 创建AI客户端
	aiClient, err := ai.NewClient(aiConfig)
	if err != nil {
		return nil, fmt.Errorf("error creating AI client: %w", err)
	}

	// 创建适配器
	ollamaAdapter := ollama.NewAdapter(aiClient)

	// 初始化文件存储
	homeDir, _ := os.UserHomeDir()
	memoriesDir := filepath.Join(homeDir, ".memself", "memories")
	skillsDir := filepath.Join(homeDir, ".memself", "skills")
	treeDir := filepath.Join(homeDir, ".memself", "knowledge_tree")

	memoryStore := filestore.NewMemoryStore(memoriesDir)
	skillStore := filestore.NewSkillStore(skillsDir)
	treeStore := filestore.NewTreeStore(treeDir)

	// 初始化向量存储
	vectorIndexPath := filepath.Join(homeDir, ".memself", "vectors", "index.hnsw")
	vectorDataPath := filepath.Join(homeDir, ".memself", "vectors", "memory_vectors.json")
	vectorStore := vector.NewStore(vectorIndexPath, vectorDataPath)

	// 初始化向量存储目录
	err = vectorStore.InitializeDirectories()
	if err != nil {
		return nil, fmt.Errorf("error initializing vector directories: %w", err)
	}

	// 加载向量索引
	err = vectorStore.LoadIndex()
	if err != nil {
		// 继续执行，因为这可能是首次运行
		fmt.Printf("Warning: error loading vector index: %v\n", err)
	}

	// 初始化其他模块
	treeManager := tree.NewManager(ollamaAdapter, treeStore, memoryStore)
	skillManager := skill.NewManager(ollamaAdapter, skillStore)
	encoder := encoding.NewEncoder(ollamaAdapter, treeManager, vectorStore)
	formatter := skillformat.NewFormatter()

	// 初始化记忆管理器
	memoryManager := memory.NewDefaultManager(memoryStore, vectorStore, treeManager)

	// 初始化上下文工程管理器
	contextEngineeringMgr := retrieval.NewContextEngineeringManager(cfg.DataRootDir, aiClient)

	app := &App{
		cfg:                   cfg,
		aiClient:              aiClient,
		memoryStore:           memoryStore,
		memoryManager:         memoryManager,
		skillStore:            skillStore,
		treeStore:             treeStore,
		vectorStore:           vectorStore,
		treeManager:           treeManager,
		skillManager:          skillManager,
		encoder:               encoder,
		formatter:             formatter,
		contextEngineeringMgr: contextEngineeringMgr,
	}

	return app, nil
}

// Ingest 添加新的记忆
func (a *App) Ingest(ctx context.Context, content string, source string, knowledgePath []string, tags []string) error {
	// 创建记忆项
	memoryItem := &filestore.MemoryItem{
		ID:            "", // 由存储层自动生成
		Content:       content,
		Source:        source,
		CreatedAt:     time.Now(),
		KnowledgePath: knowledgePath,
		Tags:          tags,
	}

	// 保存记忆
	err := a.memoryStore.SaveMemory(memoryItem)
	if err != nil {
		return fmt.Errorf("error saving memory: %w", err)
	}

	// 如果提供了知识路径，则将其添加到知识树
	if len(knowledgePath) > 0 {
		err = a.treeManager.EnsurePathExists(knowledgePath)
		if err != nil {
			return fmt.Errorf("error ensuring knowledge path exists: %w", err)
		}

		err = a.treeManager.AssociateMemoryToLeaf(memoryItem.ID, knowledgePath)
		if err != nil {
			return fmt.Errorf("error associating memory to knowledge tree: %w", err)
		}
	}

	// 生成嵌入向量并存储到向量存储中
	if a.cfg.EmbeddingModel != "" {
		embedding, err := a.aiClient.Embed(ctx, content, a.cfg.EmbeddingModel)
		if err != nil {
			// 记录错误但不中断主要流程
			fmt.Printf("Warning: error generating embedding: %v\n", err)
		} else {
			err = a.vectorStore.Add(memoryItem.ID, embedding)
			if err != nil {
				// 记录错误但不中断主要流程
				fmt.Printf("Warning: error adding vector to store: %v\n", err)
			}
		}
	}

	// 保存向量索引
	err = a.vectorStore.SaveIndex()
	if err != nil {
		return fmt.Errorf("error saving vector index: %w", err)
	}

	return nil
}

// Search 搜索记忆
func (a *App) Search(ctx context.Context, query string) ([]*filestore.MemoryItem, error) {
	// 首先尝试使用向量搜索
	var results []*filestore.MemoryItem
	
	if a.cfg.EmbeddingModel != "" {
		// 生成查询嵌入向量
		queryEmbedding, err := a.aiClient.Embed(ctx, query, a.cfg.EmbeddingModel)
		if err != nil {
			fmt.Printf("Warning: error generating query embedding: %v\n", err)
		} else {
			// 执行向量搜索
			topK := 10 // 返回前10个结果
			vectorResults, err := a.vectorStore.Search(ctx, topK, queryEmbedding)
			if err != nil {
				fmt.Printf("Warning: error searching vectors: %v\n", err)
			} else {
				// 根据向量搜索结果获取实际记忆项
				for _, id := range vectorResults {
					memory, err := a.memoryStore.GetMemoryByID(id)
					if err == nil {
						results = append(results, memory)
					}
				}
			}
		}
	}

	// 如果向量搜索没有结果或失败，执行全文搜索
	if len(results) == 0 {
		allMemories, err := a.memoryStore.ListMemories()
		if err != nil {
			return nil, fmt.Errorf("error listing memories: %w", err)
		}

		// 简单的关键词匹配
		queryLower := strings.ToLower(query)
		for _, memory := range allMemories {
			if strings.Contains(strings.ToLower(memory.Content), queryLower) ||
				strings.Contains(strings.ToLower(memory.Source), queryLower) {
				results = append(results, memory)
			}
		}
	}

	return results, nil
}

// Run 启动应用程序
func (a *App) Run(ctx context.Context) error {
	fmt.Println("Starting MemSelf application...")

	// 设置信号处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	select {
	case sig := <-sigChan:
		fmt.Printf("\nReceived signal: %v\n", sig)
		// 保存向量索引
		err := a.vectorStore.SaveIndex()
		if err != nil {
			fmt.Printf("Error saving vector index: %v\n", err)
		}
		return fmt.Errorf("received signal: %v", sig)
	case <-ctx.Done():
		return ctx.Err()
	}
}

// GetMemoryManager 获取记忆管理器
func (a *App) GetMemoryManager() *memory.FileManager {
	return a.memoryManager
}

// GetAIConfig 获取AI配置
func (a *App) GetAIConfig() *config.Config {
	return a.cfg
}

// GetAIClient 获取AI客户端
func (a *App) GetAIClient() ai.Client {
	return a.aiClient
}

// GetMemoryStore 获取记忆存储
func (a *App) GetMemoryStore() *filestore.MemoryStore {
	return a.memoryStore
}

// GetContextEngineeringManager 获取上下文工程管理器
func (a *App) GetContextEngineeringManager() *retrieval.ContextEngineeringManager {
	return a.contextEngineeringMgr
}

// DeleteMemory 删除指定ID的记忆
func (a *App) DeleteMemory(id string) error {
	return a.memoryManager.Delete(context.Background(), id)
}

// ListSkills 列出所有技能
func (a *App) ListSkills() ([]*SearchResult, error) {
	// 这是一个虚拟实现，实际实现需要根据需求
	return nil, fmt.Errorf("not implemented")
}

// ExportSkill 导出技能
func (a *App) ExportSkill(skillID, format, output string) error {
	// 这是一个虚拟实现，实际实现需要根据需求
	return fmt.Errorf("not implemented")
}

// ImportSkill 导入技能
func (a *App) ImportSkill(input, format string) error {
	// 这是一个虚拟实现，实际实现需要根据需求
	return fmt.Errorf("not implemented")
}

// RebuildIndex 重建索引
func (a *App) RebuildIndex() error {
	return a.vectorStore.SaveIndex()
}

// getTimeNow 返回当前时间（可以被模拟用于测试）
func (a *App) getTimeNow() time.Time {
	return time.Now()
}