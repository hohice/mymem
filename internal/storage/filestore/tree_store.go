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

// KnowledgeTreeNode 知识树节点
type KnowledgeTreeNode struct {
	NodeID        string   `json:"node_id"`
	Name          string   `json:"name"`
	Type          string   `json:"type"` // "category", "memory_ref", "skill_ref"
	Description   string   `json:"description"`
	ParentIDs     []string `json:"parent_ids"`
	ChildrenIDs   []string `json:"children_ids"`
	AssociatedIDs []string `json:"associated_ids"` // 关联的记忆或技能ID
	Tags          []string `json:"tags"`
	Metadata      NodeMeta `json:"metadata"`
}

// NodeMeta 节点元数据
type NodeMeta struct {
	CreatedAt    time.Time `json:"created_at"`
	LastAccessed time.Time `json:"last_accessed"`
	Confidence   float32   `json:"confidence"`
}

// TreeStore 知识树存储结构
type TreeStore struct {
	treeDir string
	mutex   sync.RWMutex
}

// NewTreeStore 创建新的知识树存储
func NewTreeStore(treeDir string) *TreeStore {
	return &TreeStore{
		treeDir: treeDir,
	}
}

// LoadTreeNode 根据ID加载树节点
func (ts *TreeStore) LoadTreeNode(id string) (*KnowledgeTreeNode, error) {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()

	// 查找匹配ID的节点文件
	files, err := os.ReadDir(ts.treeDir)
	if err != nil {
		return nil, err
	}

	filename := fmt.Sprintf("%s.json", id)
	for _, file := range files {
		if file.Name() == filename {
			filePath := filepath.Join(ts.treeDir, file.Name())
			data, err := os.ReadFile(filePath)
			if err != nil {
				return nil, err
			}

			var node KnowledgeTreeNode
			err = json.Unmarshal(data, &node)
			if err != nil {
				return nil, err
			}

			return &node, nil
		}
	}

	return nil, fmt.Errorf("tree node with ID %s not found", id)
}

// SaveTreeNode 保存树节点到文件
func (ts *TreeStore) SaveTreeNode(node *KnowledgeTreeNode) error {
	ts.mutex.Lock()
	defer ts.mutex.Unlock()

	// 确保目录存在
	if err := os.MkdirAll(ts.treeDir, 0755); err != nil {
		return err
	}

	// 生成文件名
	filename := fmt.Sprintf("%s.json", node.NodeID)
	if node.NodeID == "" {
		// 如果没有提供ID，则生成一个
		timestamp := fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
		filename = fmt.Sprintf("node_%s_%s.json", strings.ReplaceAll(node.Name, " ", "_"), timestamp)
	}

	// 将节点序列化为JSON
	data, err := json.MarshalIndent(node, "", "  ")
	if err != nil {
		return err
	}

	// 使用原子写入：先写入临时文件，然后重命名
	tempFile := filepath.Join(ts.treeDir, filename+".tmp")
	err = os.WriteFile(tempFile, data, 0644)
	if err != nil {
		return err
	}

	// 重命名临时文件为正式文件（原子操作）
	finalPath := filepath.Join(ts.treeDir, filename)
	err = os.Rename(tempFile, finalPath)
	if err != nil {
		// 尝试清理临时文件
		os.Remove(tempFile)
		return err
	}

	return nil
}

// ListTreeNodes 列出所有树节点
func (ts *TreeStore) ListTreeNodes() ([]*KnowledgeTreeNode, error) {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()

	var nodes []*KnowledgeTreeNode

	files, err := os.ReadDir(ts.treeDir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".json") {
			filePath := filepath.Join(ts.treeDir, file.Name())
			data, err := os.ReadFile(filePath)
			if err != nil {
				continue // 跳过无法读取的文件
			}

			var node KnowledgeTreeNode
			err = json.Unmarshal(data, &node)
			if err != nil {
				continue // 跳过无法解析的文件
			}

			nodes = append(nodes, &node)
		}
	}

	return nodes, nil
}

// RebuildTreePathIndex 重建树路径索引
func (ts *TreeStore) RebuildTreePathIndex() error {
	// 这里会实现重建路径索引的逻辑
	// 暂时返回nil，后续可以扩展具体实现
	return nil
}

// GetNodeByName 根据名称查找节点
func (ts *TreeStore) GetNodeByName(name string) (*KnowledgeTreeNode, error) {
	ts.mutex.RLock()
	defer ts.mutex.RUnlock()

	// 查找匹配名称的节点文件
	files, err := os.ReadDir(ts.treeDir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".json") {
			filePath := filepath.Join(ts.treeDir, file.Name())
			data, err := os.ReadFile(filePath)
			if err != nil {
				continue // 跳过无法读取的文件
			}

			var node KnowledgeTreeNode
			err = json.Unmarshal(data, &node)
			if err != nil {
				continue // 跳过无法解析的文件
			}

			if node.Name == name {
				return &node, nil
			}
		}
	}

	return nil, fmt.Errorf("tree node with name %s not found", name)
}
