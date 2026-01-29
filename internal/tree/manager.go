package tree

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hohice/memself/internal/storage/filestore"
	"github.com/hohice/memself/pkg/ollama"
)

// Manager 知识树管理器
type Manager struct {
	client      *ollama.Adapter
	treeStore   *filestore.TreeStore
	memoryStore *filestore.MemoryStore
}

// NewManager 创建新的知识树管理器
func NewManager(client *ollama.Adapter, treeStore *filestore.TreeStore, memoryStore *filestore.MemoryStore) *Manager {
	return &Manager{
		client:      client,
		treeStore:   treeStore,
		memoryStore: memoryStore,
	}
}

// Classify 对记忆进行分类，返回应归属的知识路径
func (tm *Manager) Classify(ctx context.Context, memory *filestore.MemoryItem) ([]string, error) {
	// 创建分类提示
	prompt := fmt.Sprintf(`根据以下记忆内容，为其分配最合适的一个或多个类别路径。
每个路径应该由层级组成，例如 ["工作", "项目A", "会议记录"]。
只返回JSON格式的数组，不要其他内容：
记忆内容：%s`, memory.Content)

	// 使用Ollama进行分类
	response, err := tm.client.Generate(ctx, prompt, "")
	if err != nil {
		return nil, err
	}

	// 简单处理响应 - 在实际实现中，这里应该解析JSON响应
	// 现在我们简化为返回基本路径
	if strings.Contains(strings.ToLower(response), "work") || strings.Contains(strings.ToLower(memory.Content), "work") {
		return []string{"work"}, nil
	} else if strings.Contains(strings.ToLower(response), "personal") || strings.Contains(strings.ToLower(memory.Content), "personal") {
		return []string{"personal"}, nil
	} else if strings.Contains(strings.ToLower(response), "learning") || strings.Contains(strings.ToLower(memory.Content), "learn") {
		return []string{"learning"}, nil
	}

	// 默认返回通用路径
	return []string{"general"}, nil
}

// EnsurePathExists 确保路径中的所有节点都存在
func (tm *Manager) EnsurePathExists(path []string) error {
	currentPath := []string{}

	for _, segment := range path {
		currentPath = append(currentPath, segment)

		// 检查节点是否已存在
		nodeID := strings.Join(currentPath, "_")
		_, err := tm.treeStore.LoadTreeNode(nodeID)
		if err != nil {
			// 节点不存在，创建它
			node := &filestore.KnowledgeTreeNode{
				NodeID:      nodeID,
				Name:        segment,
				Type:        "category",
				Description: fmt.Sprintf("Category for %s", segment),
				ParentIDs:   []string{},
				ChildrenIDs: []string{},
				Tags:        []string{"auto-generated"},
				Metadata: filestore.NodeMeta{
					CreatedAt: time.Now(),
				},
			}

			// 如果不是根节点，设置父节点
			if len(currentPath) > 1 {
				parentPath := currentPath[:len(currentPath)-1]
				parentID := strings.Join(parentPath, "_")
				node.ParentIDs = []string{parentID}

				// 更新父节点的子节点列表
				parentNode, err := tm.treeStore.LoadTreeNode(parentID)
				if err == nil {
					parentNode.ChildrenIDs = append(parentNode.ChildrenIDs, nodeID)
					_ = tm.treeStore.SaveTreeNode(parentNode)
				}
			}

			err = tm.treeStore.SaveTreeNode(node)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// AssociateMemoryToLeaf 将记忆关联到叶子节点
func (tm *Manager) AssociateMemoryToLeaf(memoryID string, path []string) error {
	if len(path) == 0 {
		return fmt.Errorf("path cannot be empty")
	}

	// 获取叶子节点ID
	leafNodeID := strings.Join(path, "_")

	// 加载叶子节点
	node, err := tm.treeStore.LoadTreeNode(leafNodeID)
	if err != nil {
		return err
	}

	// 将记忆ID添加到关联ID列表中
	found := false
	for _, id := range node.AssociatedIDs {
		if id == memoryID {
			found = true
			break
		}
	}

	if !found {
		node.AssociatedIDs = append(node.AssociatedIDs, memoryID)
	}

	// 保存更新后的节点
	return tm.treeStore.SaveTreeNode(node)
}

// DisassociateMemory 从知识树中解除记忆的关联
func (tm *Manager) DisassociateMemory(memoryID string) error {
	// 获取所有节点
	nodes, err := tm.treeStore.ListTreeNodes()
	if err != nil {
		return fmt.Errorf("error loading all nodes: %w", err)
	}

	// 遍历所有节点，查找包含此记忆ID的关联
	for _, node := range nodes {
		updatedAssociatedIDs := []string{}
		found := false
		
		// 过滤掉要删除的记忆ID
		for _, id := range node.AssociatedIDs {
			if id != memoryID {
				updatedAssociatedIDs = append(updatedAssociatedIDs, id)
			} else {
				found = true
			}
		}
		
		// 如果找到了要删除的记忆ID，更新节点
		if found {
			node.AssociatedIDs = updatedAssociatedIDs
			err := tm.treeStore.SaveTreeNode(node)
			if err != nil {
				return fmt.Errorf("error saving updated node: %w", err)
			}
		}
	}

	return nil
}