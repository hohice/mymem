package filestore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// MemoryItem 表示一个记忆项
type MemoryItem struct {
	ID            string    `json:"id"`
	Content       string    `json:"content"`
	Source        string    `json:"source"`
	CreatedAt     time.Time `json:"created_at"`
	KnowledgePath []string  `json:"knowledge_path"`
	Tags          []string  `json:"tags"`
}

// MemoryStore 记忆存储结构
type MemoryStore struct {
	memoriesDir string
	mutex       sync.RWMutex
}

// NewMemoryStore 创建新的记忆存储
func NewMemoryStore(memoriesDir string) *MemoryStore {
	return &MemoryStore{
		memoriesDir: memoriesDir,
	}
}

// SaveMemory 保存记忆项到文件
func (ms *MemoryStore) SaveMemory(mem *MemoryItem) error {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()

	// 确保目录存在
	if err := os.MkdirAll(ms.memoriesDir, 0755); err != nil {
		return err
	}

	// 如果没有提供ID，则生成一个
	if mem.ID == "" {
		timestamp := time.Now().UnixNano()
		mem.ID = fmt.Sprintf("mem_%d_%d", timestamp, len(mem.Content)%10000)
	}

	// 设置创建时间
	if mem.CreatedAt.IsZero() {
		mem.CreatedAt = time.Now()
	}

	// 将记忆项序列化为JSON
	data, err := json.MarshalIndent(mem, "", "  ")
	if err != nil {
		return err
	}

	// 使用原子写入：先写入临时文件，然后重命名
	filename := fmt.Sprintf("mem_%s.json", mem.ID)
	tempFile := filepath.Join(ms.memoriesDir, filename+".tmp")

	err = os.WriteFile(tempFile, data, 0644)
	if err != nil {
		return err
	}

	// 重命名临时文件为正式文件（原子操作）
	finalPath := filepath.Join(ms.memoriesDir, filename)
	err = os.Rename(tempFile, finalPath)
	if err != nil {
		// 尝试清理临时文件
		os.Remove(tempFile)
		return err
	}

	return nil
}

// GetMemoryByID 根据ID获取记忆项
func (ms *MemoryStore) GetMemoryByID(id string) (*MemoryItem, error) {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()

	// 查找匹配ID的记忆文件
	files, err := os.ReadDir(ms.memoriesDir)
	if err != nil {
		return nil, err
	}

	filename := fmt.Sprintf("mem_%s.json", id)
	for _, file := range files {
		if file.Name() == filename {
			filePath := filepath.Join(ms.memoriesDir, file.Name())
			data, err := os.ReadFile(filePath)
			if err != nil {
				return nil, err
			}

			var mem MemoryItem
			err = json.Unmarshal(data, &mem)
			if err != nil {
				return nil, err
			}

			return &mem, nil
		}
	}

	return nil, fmt.Errorf("memory with ID %s not found", id)
}

// DeleteMemory 根据ID删除记忆项
func (ms *MemoryStore) DeleteMemory(id string) error {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()

	// 构造文件名
	filename := fmt.Sprintf("mem_%s.json", id)
	filePath := filepath.Join(ms.memoriesDir, filename)

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("memory with ID %s not found", id)
	}

	// 删除文件
	err := os.Remove(filePath)
	if err != nil {
		return fmt.Errorf("error removing memory file: %w", err)
	}

	return nil
}

// ListMemories 列出所有记忆项
func (ms *MemoryStore) ListMemories() ([]*MemoryItem, error) {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()

	var memories []*MemoryItem

	files, err := os.ReadDir(ms.memoriesDir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if strings.HasPrefix(file.Name(), "mem_") && strings.HasSuffix(file.Name(), ".json") {
			filePath := filepath.Join(ms.memoriesDir, file.Name())
			data, err := os.ReadFile(filePath)
			if err != nil {
				continue // 跳过无法读取的文件
			}

			var mem MemoryItem
			err = json.Unmarshal(data, &mem)
			if err != nil {
				continue // 跳过无法解析的文件
			}

			memories = append(memories, &mem)
		}
	}

	return memories, nil
}