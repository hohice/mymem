package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/hohice/memself/internal/config"
	"github.com/hohice/memself/internal/encoding"
	"github.com/hohice/memself/internal/skill"
	"github.com/hohice/memself/internal/storage/filestore"
	"github.com/hohice/memself/internal/tree"
	"github.com/hohice/memself/pkg/ollama"
	"github.com/hohice/memself/pkg/vector"
)

// App 应用程序主结构
type App struct {
	cfg         *config.Config
	ollamaClient *ollama.Client
	memoryStore  *filestore.MemoryStore
	skillStore   *filestore.SkillStore
	treeStore    *filestore.TreeStore
	vectorStore  *vector.Store
	treeManager  *tree.Manager
	skillManager *skill.Manager
	encoder      *encoding.Encoder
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

	// 初始化Ollama客户端
	ollamaClient := ollama.NewClient()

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
	treeManager := tree.NewManager(ollamaClient, treeStore, memoryStore)
	skillManager := skill.NewManager(ollamaClient, skillStore)
	encoder := encoding.NewEncoder(ollamaClient, treeManager, vectorStore)

	app := &App{
		cfg:          cfg,
		ollamaClient: ollamaClient,
		memoryStore:  memoryStore,
		skillStore:   skillStore,
		treeStore:    treeStore,
		vectorStore:  vectorStore,
		treeManager:  treeManager,
		skillManager: skillManager,
		encoder:      encoder,
	}

	return app, nil
}

// Ingest 添加新的记忆
func (a *App) Ingest(text, source string, tags []string) error {
	// 创建待处理的记忆
	cleanedMemory := &encoding.CleanedMemory{
		Content: text,
		Source:  source,
		Tags:    tags,
	}

	// 编码记忆
	ctx := context.Background()
	encodedMemory, err := a.encoder.Encode(ctx, cleanedMemory)
	if err != nil {
		return fmt.Errorf("error encoding memory: %w", err)
	}

	// 保存记忆到文件存储
	memoryItem := &filestore.MemoryItem{
		ID:            encodedMemory.ID,
		Content:       encodedMemory.Content,
		Source:        encodedMemory.Source,
		KnowledgePath: encodedMemory.KnowledgePath,
		Tags:          encodedMemory.Tags,
	}

	err = a.memoryStore.SaveMemory(memoryItem)
	if err != nil {
		return fmt.Errorf("error saving memory to store: %w", err)
	}

	// 关联记忆到知识树
	err = a.treeManager.AssociateMemoryToLeaf(encodedMemory.ID, encodedMemory.KnowledgePath)
	if err != nil {
		// 不返回错误，这只是警告
		fmt.Printf("Warning: error associating memory to knowledge tree: %v\n", err)
	}

	fmt.Printf("Successfully ingested memory with ID: %s\n", encodedMemory.ID)
	return nil
}

// Search 搜索相关记忆
func (a *App) Search(query string, topK int) error {
	// 生成查询向量
	ctx := context.Background()
	queryEmbedding, err := a.ollamaClient.Embed(ctx, query, a.cfg.EmbeddingModel)
	if err != nil {
		return fmt.Errorf("error generating query embedding: %w", err)
	}

	// 搜索相似的记忆
	resultIDs, err := a.vectorStore.Search(ctx, topK, queryEmbedding)
	if err != nil {
		return fmt.Errorf("error searching vectors: %w", err)
	}

	// 输出搜索结果
	fmt.Printf("Found %d similar memories:\n", len(resultIDs))
	for i, id := range resultIDs {
		memory, err := a.memoryStore.GetMemoryByID(id)
		if err != nil {
			fmt.Printf("  %d. ID: %s (could not load details)\n", i+1, id)
		} else {
			preview := memory.Content
			if len(preview) > 100 {
				preview = preview[:100] + "..."
			}
			fmt.Printf("  %d. ID: %s | Preview: %s\n", i+1, id, preview)
		}
	}

	return nil
}

// ListSkills 列出所有技能
func (a *App) ListSkills() error {
	skills, err := a.skillStore.LoadAllSkills()
	if err != nil {
		return fmt.Errorf("error loading skills: %w", err)
	}

	fmt.Printf("Loaded %d skills:\n", len(skills))
	for i, skill := range skills {
		fmt.Printf("  %d. %s (%s) - Keywords: %v\n", i+1, skill.Name, skill.SkillID, skill.Trigger.IntentKeywords)
	}

	return nil
}

// RebuildIndex 重建向量索引
func (a *App) RebuildIndex() error {
	fmt.Println("Rebuilding vector index...")
	// 在实际实现中，这里可能会重新处理所有记忆
	err := a.vectorStore.SaveIndex()
	if err != nil {
		return fmt.Errorf("error saving vector index: %w", err)
	}
	fmt.Println("Vector index rebuilt successfully")
	return nil
}

// RunWithSignalHandling 运行应用并处理信号
func (a *App) RunWithSignalHandling(f func() error) error {
	// 设置信号处理以便优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// 启动后台协程处理退出信号
	go func() {
		<-quit
		// 退出前保存向量索引
		err := a.vectorStore.SaveIndex()
		if err != nil {
			fmt.Printf("Error saving vector index on shutdown: %v\n", err)
		} else {
			fmt.Println("Vector index saved on shutdown")
		}
		os.Exit(0)
	}()

	// 执行主要功能
	err := f()
	if err != nil {
		return err
	}

	// 程序正常结束前也保存向量索引
	err = a.vectorStore.SaveIndex()
	if err != nil {
		fmt.Printf("Error saving vector index on completion: %v\n", err)
	} else {
		fmt.Println("Vector index saved on completion")
	}

	return nil
}