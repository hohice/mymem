package vector

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// MemoryVector 表示一个内存向量
type MemoryVector struct {
	ID      string    `json:"id" parquet:"id"`
	Vector  []float32 `json:"vector" parquet:"vector"`
	Created int64     `json:"created" parquet:"created"`
}

// VectorItem 存储向量及其相关信息
type VectorItem struct {
	ID      string    `json:"id"`
	Vector  []float32 `json:"vector"`
	Created int64     `json:"created"`
}

// Store 向量存储结构
type Store struct {
	items     map[string]VectorItem
	indexPath string
	dataPath  string
	mutex     sync.RWMutex
}

// NewStore 创建新的向量存储
func NewStore(indexPath, dataPath string) *Store {
	return &Store{
		items:     make(map[string]VectorItem),
		indexPath: indexPath,
		dataPath:  dataPath,
	}
}

// LoadIndex 从文件加载向量索引
func (vs *Store) LoadIndex() error {
	vs.mutex.Lock()
	defer vs.mutex.Unlock()

	fileInfo, err := os.Stat(vs.dataPath)
	if os.IsNotExist(err) {
		// 如果文件不存在，初始化空索引
		vs.items = make(map[string]VectorItem)
		return nil
	} else if err != nil {
		return err
	}

	if fileInfo.Size() == 0 {
		// 如果文件为空，初始化空索引
		vs.items = make(map[string]VectorItem)
		return nil
	}

	// 读取现有的向量数据
	data, err := os.ReadFile(vs.dataPath)
	if err != nil {
		return err
	}

	// 反序列化向量数据
	var items []VectorItem
	err = json.Unmarshal(data, &items)
	if err != nil {
		return err
	}

	// 构建内存索引
	vs.items = make(map[string]VectorItem)
	for _, item := range items {
		vs.items[item.ID] = item
	}

	return nil
}

// SaveIndex 将向量索引保存到文件
func (vs *Store) SaveIndex() error {
	vs.mutex.RLock()
	defer vs.mutex.RUnlock()

	// 准备要保存的数据
	items := make([]VectorItem, 0, len(vs.items))
	for _, item := range vs.items {
		items = append(items, item)
	}

	// 序列化数据
	data, err := json.Marshal(items)
	if err != nil {
		return err
	}

	// 原子写入：先写入临时文件，然后重命名
	tempFile := vs.dataPath + ".tmp"
	err = os.WriteFile(tempFile, data, 0644)
	if err != nil {
		return err
	}

	// 重命名临时文件为正式文件（原子操作）
	err = os.Rename(tempFile, vs.dataPath)
	if err != nil {
		// 尝试清理临时文件
		os.Remove(tempFile)
		return err
	}

	return nil
}

// Add 添加向量到索引
func (vs *Store) Add(id string, vec []float32) error {
	vs.mutex.Lock()
	defer vs.mutex.Unlock()

	item := VectorItem{
		ID:      id,
		Vector:  vec,
		Created: 0, // 实际时间戳会在实际实现中设置
	}

	vs.items[id] = item
	return nil
}

// Delete 从索引中删除向量
func (vs *Store) Delete(ctx context.Context, id string) error {
	vs.mutex.Lock()
	defer vs.mutex.Unlock()

	// 检查向量是否存在
	if _, exists := vs.items[id]; !exists {
		return nil // 如果不存在，直接返回，不报错
	}

	// 从内存索引中删除
	delete(vs.items, id)
	return nil
}

// Search 在向量空间中搜索最相似的项
func (vs *Store) Search(ctx context.Context, topK int, query []float32) ([]string, error) {
	vs.mutex.RLock()
	defer vs.mutex.RUnlock()

	// 计算查询向量与所有存储向量的距离
	type distanceResult struct {
		id       string
		distance float64
	}

	results := make([]distanceResult, 0)

	for id, item := range vs.items {
		dist := euclideanDistance(query, item.Vector)
		results = append(results, distanceResult{id: id, distance: dist})
	}

	// 按距离排序
	sort.Slice(results, func(i, j int) bool {
		return results[i].distance < results[j].distance
	})

	// 返回topK个结果
	k := topK
	if len(results) < topK {
		k = len(results)
	}

	ids := make([]string, k)
	for i := 0; i < k; i++ {
		ids[i] = results[i].id
	}

	return ids, nil
}

// euclideanDistance 计算欧几里得距离
func euclideanDistance(a, b []float32) float64 {
	if len(a) != len(b) {
		return math.MaxFloat64
	}

	var sum float64
	for i := range a {
		diff := float64(a[i] - b[i])
		sum += diff * diff
	}
	return math.Sqrt(sum)
}

// InitializeDirectories 初始化必要的目录
func (vs *Store) InitializeDirectories() error {
	indexDir := filepath.Dir(vs.indexPath)
	if err := os.MkdirAll(indexDir, 0755); err != nil {
		return err
	}

	dataDir := filepath.Dir(vs.dataPath)
	return os.MkdirAll(dataDir, 0755)
}