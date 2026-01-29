package memory

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hohice/memself/internal/storage/filestore"
	"github.com/rs/zerolog/log"
)

// FileManager 基于文件存储的记忆管理器实现
type FileManager struct {
	memoryStore  *filestore.MemoryStore
	vectorStore  interface{} // 向量存储接口（需要适配）
	treeManager  interface{} // 知识树管理器（需要适配）
	mutex        sync.RWMutex
	stats        *Stats
	lastStatsUpdate time.Time
}

// NewFileManager 创建基于文件的记忆管理器
func NewFileManager(memoryStore *filestore.MemoryStore, vectorStore, treeManager interface{}) *FileManager {
	return &FileManager{
		memoryStore:  memoryStore,
		vectorStore:  vectorStore,
		treeManager:  treeManager,
		stats:        &Stats{},
	}
}

// Create 创建记忆项
func (fm *FileManager) Create(ctx context.Context, item *Item) error {
	fm.mutex.Lock()
	defer fm.mutex.Unlock()

	// 更新时间戳
	now := time.Now()
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	item.UpdatedAt = now
	item.LastAccessed = now
	if item.AccessCount == 0 {
		item.AccessCount = 1
	}

	// 如果没有设置重要性，默认为0.5
	if item.Importance == 0 {
		switch item.MemoryType {
		case ExplicitFact:
			item.Importance = 0.9 // 高重要性
		case LLMInference:
			item.Importance = 0.3 // 低重要性
		case SensitiveInfo:
			item.Importance = 0.7 // 高重要性但需要保护
		case FrequentAccess:
			item.Importance = 0.8 // 高重要性
		default:
			item.Importance = 0.5 // 一般重要性
		}
	}

	// 如果没有设置置信度，默认为0.5
	if item.Confidence == 0 {
		switch item.MemoryType {
		case ExplicitFact:
			item.Confidence = 0.9 // 高置信度
		case LLMInference:
			item.Confidence = 0.6 // 中等置信度
		case ShortTermContext:
			item.Confidence = 0.8 // 高置信度但短期
		default:
			item.Confidence = 0.5 // 一般置信度
		}
	}

	// 如果是短期上下文记忆，设置过期时间
	if item.MemoryType == ShortTermContext && item.Expiration == nil {
		exp := now.Add(2 * time.Hour) // 默认2小时后过期
		item.Expiration = &exp
	}

	// 转换为 filestore.MemoryItem
	memoryItem := &filestore.MemoryItem{
		ID:            item.ID,
		Content:       item.Content,
		Source:        item.Source,
		CreatedAt:     item.CreatedAt,
		KnowledgePath: item.KnowledgePath,
		Tags:          item.Tags,
	}

	// 保存到文件存储
	err := fm.memoryStore.SaveMemory(memoryItem)
	if err != nil {
		return fmt.Errorf("failed to save memory item: %w", err)
	}

	// 更新统计信息
	fm.updateStatsCache()

	return nil
}

// Get 获取记忆项
func (fm *FileManager) Get(ctx context.Context, id string) (*Item, error) {
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	memoryItem, err := fm.memoryStore.GetMemoryByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get memory item: %w", err)
	}

	now := time.Now()
	// 转换为 Item
	item := &Item{
		ID:            memoryItem.ID,
		Content:       memoryItem.Content,
		Source:        memoryItem.Source,
		CreatedAt:     memoryItem.CreatedAt,
		UpdatedAt:     memoryItem.CreatedAt, // 文件存储中可能没有单独的更新时间
		KnowledgePath: memoryItem.KnowledgePath,
		Tags:          memoryItem.Tags,
		Importance:    0.5, // 默认重要性
		LastAccessed:  now, // 记录访问时间
		Metadata:      make(map[string]interface{}),
		MemoryType:    General, // 默认类型
		Confidence:    0.5, // 默认置信度
		AccessCount:   1, // 首次访问
	}

	// 更新访问计数和时间
	fm.updateAccessInfo(item)

	return item, nil
}

// Update 更新记忆项
func (fm *FileManager) Update(ctx context.Context, item *Item) error {
	fm.mutex.Lock()
	defer fm.mutex.Unlock()

	// 更新时间戳
	item.UpdatedAt = time.Now()

	// 转换为 filestore.MemoryItem
	memoryItem := &filestore.MemoryItem{
		ID:            item.ID,
		Content:       item.Content,
		Source:        item.Source,
		CreatedAt:     item.CreatedAt,
		KnowledgePath: item.KnowledgePath,
		Tags:          item.Tags,
	}

	// 保存到文件存储
	err := fm.memoryStore.SaveMemory(memoryItem)
	if err != nil {
		return fmt.Errorf("failed to update memory item: %w", err)
	}

	// 更新统计信息
	fm.updateStatsCache()

	return nil
}

// Delete 删除记忆项
func (fm *FileManager) Delete(ctx context.Context, id string) error {
	fm.mutex.Lock()
	defer fm.mutex.Unlock()

	// 从文件存储删除
	err := fm.memoryStore.DeleteMemory(id)
	if err != nil {
		return fmt.Errorf("failed to delete memory from store: %w", err)
	}

	// 从向量存储删除（如果存在）
	if fm.vectorStore != nil {
		// 这里需要适配向量存储的删除方法
		// TODO: 实现向量存储的删除
	}

	// 从知识树解除关联（如果存在）
	if fm.treeManager != nil {
		// 这里需要适配知识树的解除关联方法
		// TODO: 实现知识树的解除关联
	}

	// 更新统计信息
	fm.updateStatsCache()

	return nil
}

// List 列出记忆项
func (fm *FileManager) List(ctx context.Context, opts *ListOptions) ([]*Item, error) {
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	// 使用 MemoryStore 的 ListMemories 方法
	filestoreItems, err := fm.memoryStore.ListMemories()
	if err != nil {
		return nil, fmt.Errorf("failed to list memory items: %w", err)
	}

	var items []*Item
	for _, filestoreItem := range filestoreItems {
		item := &Item{
			ID:            filestoreItem.ID,
			Content:       filestoreItem.Content,
			Source:        filestoreItem.Source,
			CreatedAt:     filestoreItem.CreatedAt,
			UpdatedAt:     filestoreItem.CreatedAt, // 文件存储中可能没有单独的更新时间
			KnowledgePath: filestoreItem.KnowledgePath,
			Tags:          filestoreItem.Tags,
			Importance:    0.5, // 默认重要性
			LastAccessed:  time.Now(), // 记录访问时间
			Metadata:      make(map[string]interface{}),
			MemoryType:    General, // 默认类型
			Confidence:    0.5, // 默认置信度
			AccessCount:   0, // 从文件中读取不到访问计数，先设为0
		}
		items = append(items, item)
	}

	// 应用排序
	fm.applySorting(items, opts)

	// 应用分页
	items = fm.applyPagination(items, opts)

	return items, nil
}

// BatchCreate 批量创建记忆项
func (fm *FileManager) BatchCreate(ctx context.Context, items []*Item) error {
	fm.mutex.Lock()
	defer fm.mutex.Unlock()

	for _, item := range items {
		err := fm.Create(ctx, item)
		if err != nil {
			return fmt.Errorf("failed to create item %s: %w", item.ID, err)
		}
	}

	// 更新统计信息
	fm.updateStatsCache()

	return nil
}

// BatchUpdate 批量更新记忆项
func (fm *FileManager) BatchUpdate(ctx context.Context, items []*Item) error {
	fm.mutex.Lock()
	defer fm.mutex.Unlock()

	for _, item := range items {
		err := fm.Update(ctx, item)
		if err != nil {
			return fmt.Errorf("failed to update item %s: %w", item.ID, err)
		}
	}

	// 更新统计信息
	fm.updateStatsCache()

	return nil
}

// BatchDelete 批量删除记忆项
func (fm *FileManager) BatchDelete(ctx context.Context, ids []string) error {
	fm.mutex.Lock()
	defer fm.mutex.Unlock()

	for _, id := range ids {
		err := fm.Delete(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to delete item %s: %w", id, err)
		}
	}

	// 更新统计信息
	fm.updateStatsCache()

	return nil
}

// Search 搜索记忆项
func (fm *FileManager) Search(ctx context.Context, query string, opts *SearchOptions) ([]*Item, error) {
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	allItems, err := fm.List(ctx, &opts.ListOptions)
	if err != nil {
		return nil, err
	}

	var results []*Item
	queryLower := strings.ToLower(query)

	for _, item := range allItems {
		// 检查内容是否匹配
		if strings.Contains(strings.ToLower(item.Content), queryLower) ||
		   strings.Contains(strings.ToLower(item.Source), queryLower) {
			results = append(results, item)
		}
	}

	// 应用搜索特定的过滤
	results = fm.applySearchFilters(results, opts)

	// 应用排序
	fm.applySorting(results, &opts.ListOptions)

	// 应用分页
	results = fm.applyPagination(results, &opts.ListOptions)

	return results, nil
}

// FindByTags 根据标签查找记忆项
func (fm *FileManager) FindByTags(ctx context.Context, tags []string, opts *ListOptions) ([]*Item, error) {
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	allItems, err := fm.List(ctx, opts)
	if err != nil {
		return nil, err
	}

	var results []*Item
	tagSet := make(map[string]bool)
	for _, tag := range tags {
		tagSet[strings.ToLower(tag)] = true
	}

	for _, item := range allItems {
		for _, tag := range item.Tags {
			if tagSet[strings.ToLower(tag)] {
				results = append(results, item)
				break
			}
		}
	}

	return results, nil
}

// FindByPath 根据知识路径查找记忆项
func (fm *FileManager) FindByPath(ctx context.Context, path []string, opts *ListOptions) ([]*Item, error) {
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	allItems, err := fm.List(ctx, opts)
	if err != nil {
		return nil, err
	}

	var results []*Item
	pathStr := strings.Join(path, "/")

	for _, item := range allItems {
		itemPathStr := strings.Join(item.KnowledgePath, "/")
		if strings.HasPrefix(itemPathStr, pathStr) {
			results = append(results, item)
		}
	}

	return results, nil
}

// FindByType 根据记忆类型查找记忆项
func (fm *FileManager) FindByType(ctx context.Context, memoryType MemoryType, opts *ListOptions) ([]*Item, error) {
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	allItems, err := fm.List(ctx, opts)
	if err != nil {
		return nil, err
	}

	var results []*Item
	for _, item := range allItems {
		if item.MemoryType == memoryType {
			results = append(results, item)
		}
	}

	return results, nil
}

// Organize 整理记忆项
func (fm *FileManager) Organize(ctx context.Context, strategy OrganizeStrategy) error {
	fm.mutex.Lock()
	defer fm.mutex.Unlock()

	log.Info().Str("strategy", strategy.Name()).Msg("Starting memory organization")
	
	err := strategy.Execute(ctx, fm)
	if err != nil {
		log.Error().Err(err).Str("strategy", strategy.Name()).Msg("Memory organization failed")
		return fmt.Errorf("failed to organize memory with strategy %s: %w", strategy.Name(), err)
	}

	log.Info().Str("strategy", strategy.Name()).Msg("Memory organization completed")
	
	// 更新统计信息
	fm.updateStatsCache()

	return nil
}

// Compress 压缩记忆项
func (fm *FileManager) Compress(ctx context.Context, strategy CompressStrategy) error {
	fm.mutex.Lock()
	defer fm.mutex.Unlock()

	log.Info().Str("strategy", strategy.Name()).Msg("Starting memory compression")
	
	err := strategy.Execute(ctx, fm)
	if err != nil {
		log.Error().Err(err).Str("strategy", strategy.Name()).Msg("Memory compression failed")
		return fmt.Errorf("failed to compress memory with strategy %s: %w", strategy.Name(), err)
	}

	log.Info().Str("strategy", strategy.Name()).Msg("Memory compression completed")
	
	// 更新统计信息
	fm.updateStatsCache()

	return nil
}

// Forget 道忘记忆项
func (fm *FileManager) Forget(ctx context.Context, strategy ForgetStrategy) error {
	fm.mutex.Lock()
	defer fm.mutex.Unlock()

	log.Info().Str("strategy", strategy.Name()).Msg("Starting memory forgetting process")
	
	// 获取所有记忆项
	items, err := fm.List(ctx, &ListOptions{})
	if err != nil {
		return fmt.Errorf("failed to get items for forgetting: %w", err)
	}

	var toForget []string
	for _, item := range items {
		if strategy.ShouldForget(item) {
			toForget = append(toForget, item.ID)
		}
	}

	// 删除标记的记忆项
	for _, id := range toForget {
		err := fm.Delete(ctx, id)
		if err != nil {
			log.Error().Err(err).Str("id", id).Msg("Failed to forget memory item")
			// 继续处理其他项，不中断整个过程
		} else {
			log.Info().Str("id", id).Msg("Forgot memory item")
		}
	}

	log.Info().
		Int("count", len(toForget)).
		Str("strategy", strategy.Name()).
		Msg("Memory forgetting process completed")
	
	// 更新统计信息
	fm.updateStatsCache()

	return nil
}

// GetStats 获取统计信息
func (fm *FileManager) GetStats(ctx context.Context) (*Stats, error) {
	fm.mutex.RLock()
	defer fm.mutex.RUnlock()

	// 如果缓存的统计信息是新的，则直接返回
	if time.Since(fm.lastStatsUpdate) < time.Minute {
		return fm.stats, nil
	}

	// 否则重新计算统计信息
	return fm.calculateStats(ctx)
}

// Cleanup 清理资源
func (fm *FileManager) Cleanup(ctx context.Context) error {
	fm.mutex.Lock()
	defer fm.mutex.Unlock()

	log.Info().Msg("Starting memory cleanup")

	// 执行各种清理任务
	err := fm.cleanupOrphanedFiles()
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup orphaned files")
		// 不返回错误，继续执行其他清理任务
	}

	err = fm.cleanupInvalidEntries()
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup invalid entries")
		// 不返回错误，继续执行其他清理任务
	}

	log.Info().Msg("Memory cleanup completed")
	
	// 更新统计信息
	fm.updateStatsCache()

	return nil
}

// Close 关闭管理器
func (fm *FileManager) Close() error {
	log.Info().Msg("Closing memory manager")
	
	// 执行清理操作
	ctx := context.Background()
	err := fm.Cleanup(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Error during cleanup when closing")
	}
	
	return nil
}

// 辅助方法

func (fm *FileManager) applySorting(items []*Item, opts *ListOptions) {
	if opts.SortBy == "" {
		opts.SortBy = "created_at"
	}

	sort.Slice(items, func(i, j int) bool {
		var less bool
		
		switch opts.SortBy {
		case "created_at":
			less = items[i].CreatedAt.Before(items[j].CreatedAt)
		case "updated_at":
			less = items[i].UpdatedAt.Before(items[j].UpdatedAt)
		case "importance":
			less = items[i].Importance < items[j].Importance
		case "accessed_at":
			less = items[i].LastAccessed.Before(items[j].LastAccessed)
		case "access_count":
			less = items[i].AccessCount < items[j].AccessCount
		default:
			less = items[i].CreatedAt.Before(items[j].CreatedAt)
		}
		
		if opts.SortDesc {
			return !less
		}
		return less
	})
}

func (fm *FileManager) applyPagination(items []*Item, opts *ListOptions) []*Item {
	if opts.PageSize <= 0 {
		opts.PageSize = 20
	}
	if opts.Page <= 0 {
		opts.Page = 1
	}

	start := (opts.Page - 1) * opts.PageSize
	if start >= len(items) {
		return []*Item{}
	}

	end := start + opts.PageSize
	if end > len(items) {
		end = len(items)
	}

	return items[start:end]
}

func (fm *FileManager) applySearchFilters(items []*Item, opts *SearchOptions) []*Item {
	if opts.MinScore > 0 {
		// 过滤低于最小分数的项目
		filtered := make([]*Item, 0)
		for _, item := range items {
			if item.Importance >= opts.MinScore {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	if len(opts.IncludeTags) > 0 {
		// 只包含具有指定标签的项目
		tagSet := make(map[string]bool)
		for _, tag := range opts.IncludeTags {
			tagSet[tag] = true
		}
		
		filtered := make([]*Item, 0)
		for _, item := range items {
			hasTag := false
			for _, tag := range item.Tags {
				if tagSet[tag] {
					hasTag = true
					break
				}
			}
			if hasTag {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	if len(opts.ExcludeTags) > 0 {
		// 排除具有指定标签的项目
		tagSet := make(map[string]bool)
		for _, tag := range opts.ExcludeTags {
			tagSet[tag] = true
		}
		
		filtered := make([]*Item, 0)
		for _, item := range items {
			hasExcludedTag := false
			for _, tag := range item.Tags {
				if tagSet[tag] {
					hasExcludedTag = true
					break
				}
			}
			if !hasExcludedTag {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	if opts.DateRange != nil {
		// 过滤日期范围内的项目
		filtered := make([]*Item, 0)
		for _, item := range items {
			if item.CreatedAt.After(opts.DateRange.Start) && item.CreatedAt.Before(opts.DateRange.End) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	if opts.MaxResults > 0 && opts.MaxResults < len(items) {
		items = items[:opts.MaxResults]
	}

	return items
}

func (fm *FileManager) updateAccessInfo(item *Item) {
	// 更新访问计数
	item.AccessCount++
	item.LastAccessed = time.Now()
	
	// 如果是高频访问记忆，提升重要性
	if item.AccessCount > 10 { // 假设访问超过10次为高频
		item.MemoryType = FrequentAccess
		if item.Importance < 0.8 {
			item.Importance = 0.8
		}
	}
	
	// 检查是否过期
	if item.Expiration != nil && time.Now().After(*item.Expiration) {
		// 标记为已过期，可以考虑在其他地方处理过期逻辑
		log.Info().Str("id", item.ID).Msg("Memory item has expired")
	}
}

func (fm *FileManager) updateStatsCache() {
	// 更新缓存的统计信息时间戳
	fm.lastStatsUpdate = time.Now()
}

func (fm *FileManager) calculateStats(ctx context.Context) (*Stats, error) {
	items, err := fm.List(ctx, &ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get items for stats calculation: %w", err)
	}

	stats := &Stats{
		TotalCount:      len(items),
		TagDistribution: make(map[string]int),
		PathDistribution: make(map[string]int),
		TypeDistribution: make(map[MemoryType]int),
	}

	var totalImportance float64
	var totalConfidence float64
	var totalSize int64

	for _, item := range items {
		// 计算总大小（估算）
		totalSize += int64(len(item.Content) + len(item.Source))

		// 统计标签分布
		for _, tag := range item.Tags {
			stats.TagDistribution[tag]++
		}

		// 统计路径分布
		if len(item.KnowledgePath) > 0 {
			pathKey := strings.Join(item.KnowledgePath, "/")
			stats.PathDistribution[pathKey]++
		}

		// 统计类型分布
		stats.TypeDistribution[item.MemoryType]++

		// 累积重要性和置信度
		totalImportance += item.Importance
		totalConfidence += item.Confidence

		// 更新最老和最新的记忆时间
		if stats.OldestMemory.IsZero() || item.CreatedAt.Before(stats.OldestMemory) {
			stats.OldestMemory = item.CreatedAt
		}
		if stats.NewestMemory.IsZero() || item.CreatedAt.After(stats.NewestMemory) {
			stats.NewestMemory = item.CreatedAt
		}
	}

	if len(items) > 0 {
		stats.AvgImportance = totalImportance / float64(len(items))
		stats.AvgConfidence = totalConfidence / float64(len(items))
	}

	stats.TotalSize = totalSize

	// 更新缓存
	fm.stats = stats
	fm.lastStatsUpdate = time.Now()

	return stats, nil
}

func (fm *FileManager) cleanupOrphanedFiles() error {
	// 实现清理孤立文件的逻辑
	return nil
}

func (fm *FileManager) cleanupInvalidEntries() error {
	// 实现清理无效条目的逻辑
	return nil
}