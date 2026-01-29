package encoding

import (
	"context"
	"fmt"

	"github.com/hohice/memself/internal/storage/filestore"
	"github.com/hohice/memself/internal/tree"
	"github.com/hohice/memself/pkg/ollama"
	"github.com/hohice/memself/pkg/vector"
)

// CleanedMemory 清理后的记忆结构
type CleanedMemory struct {
	ID      string
	Content string
	Source  string
	Tags    []string
}

// EncodedMemory 编码后的记忆结构
type EncodedMemory struct {
	ID            string
	Content       string
	Source        string
	Tags          []string
	Embedding     []float32
	KnowledgePath []string
}

// Encoder 编码器
type Encoder struct {
	ollamaClient *ollama.Adapter
	treeManager  *tree.Manager
	vectorStore  *vector.Store
}

// NewEncoder 创建新的编码器
func NewEncoder(ollamaClient *ollama.Adapter, treeManager *tree.Manager, vectorStore *vector.Store) *Encoder {
	return &Encoder{
		ollamaClient: ollamaClient,
		treeManager:  treeManager,
		vectorStore:  vectorStore,
	}
}

// Encode 编码记忆，生成嵌入向量和知识路径
func (enc *Encoder) Encode(ctx context.Context, cleaned *CleanedMemory) (*EncodedMemory, error) {
	// 生成嵌入向量
	embedding, err := enc.ollamaClient.Embed(ctx, cleaned.Content, "")
	if err != nil {
		return nil, fmt.Errorf("failed to generate embedding: %w", err)
	}

	// 创建记忆项用于分类
	memoryItem := &filestore.MemoryItem{
		ID:      cleaned.ID,
		Content: cleaned.Content,
		Source:  cleaned.Source,
		Tags:    cleaned.Tags,
	}

	// 分类记忆到知识路径
	knowledgePath, err := enc.treeManager.Classify(ctx, memoryItem)
	if err != nil {
		// 如果分类失败，使用默认路径
		knowledgePath = []string{"general"}
	}

	// 确保路径存在
	err = enc.treeManager.EnsurePathExists(knowledgePath)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure path exists: %w", err)
	}

	// 创建编码后的记忆
	encoded := &EncodedMemory{
		ID:            cleaned.ID,
		Content:       cleaned.Content,
		Source:        cleaned.Source,
		Tags:          cleaned.Tags,
		Embedding:     embedding,
		KnowledgePath: knowledgePath,
	}

	// 将向量添加到向量存储
	err = enc.vectorStore.Add(encoded.ID, encoded.Embedding)
	if err != nil {
		return nil, fmt.Errorf("failed to add vector to store: %w", err)
	}

	return encoded, nil
}

// BatchEncode 批量编码记忆
func (enc *Encoder) BatchEncode(ctx context.Context, cleanedList []*CleanedMemory) ([]*EncodedMemory, error) {
	var encodedList []*EncodedMemory

	for _, cleaned := range cleanedList {
		encoded, err := enc.Encode(ctx, cleaned)
		if err != nil {
			return nil, err
		}
		encodedList = append(encodedList, encoded)
	}

	return encodedList, nil
}
