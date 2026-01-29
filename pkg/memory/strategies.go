package memory

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// ConsolidateStrategy 合并策略 - 合并相似的记忆项
type ConsolidateStrategy struct {
	Threshold float64 // 相似度阈值
}

func NewConsolidateStrategy(threshold float64) *ConsolidateStrategy {
	return &ConsolidateStrategy{
		Threshold: threshold,
	}
}

func (s *ConsolidateStrategy) Name() string {
	return fmt.Sprintf("consolidate_%v", s.Threshold)
}

func (s *ConsolidateStrategy) Execute(ctx context.Context, manager Manager) error {
	// 获取所有记忆项
	_, err := manager.List(ctx, &ListOptions{})
	if err != nil {
		return fmt.Errorf("failed to list items for consolidation: %w", err)
	}

	// 这里需要实现具体的合并逻辑
	// 简单示例：找出相似的记忆项并合并它们
	// 实际实现会更复杂，可能涉及向量相似度计算等

	return nil
}

// DeduplicateStrategy 去重策略 - 删除重复的记忆项
type DeduplicateStrategy struct {
	ExactMatch bool // 是否严格匹配
}

func NewDeduplicateStrategy(exactMatch bool) *DeduplicateStrategy {
	return &DeduplicateStrategy{
		ExactMatch: exactMatch,
	}
}

func (s *DeduplicateStrategy) Name() string {
	if s.ExactMatch {
		return "deduplicate_exact"
	}
	return "deduplicate_fuzzy"
}

func (s *DeduplicateStrategy) Execute(ctx context.Context, manager Manager) error {
	// 获取所有记忆项
	items, err := manager.List(ctx, &ListOptions{})
	if err != nil {
		return fmt.Errorf("failed to list items for deduplication: %w", err)
	}

	// 创建内容到ID的映射，用于检测重复
	contentMap := make(map[string][]string)
	for _, item := range items {
		if s.ExactMatch {
			contentMap[item.Content] = append(contentMap[item.Content], item.ID)
		} else {
			// 模糊匹配逻辑（简化版，实际应使用更复杂的算法）
			found := false
			for content, ids := range contentMap {
				if calculateSimilarity(item.Content, content) > 0.8 {
					contentMap[content] = append(ids, item.ID)
					found = true
					break
				}
			}
			if !found {
				contentMap[item.Content] = []string{item.ID}
			}
		}
	}

	// 删除重复项（保留第一个）
	for _, ids := range contentMap {
		if len(ids) > 1 {
			// 删除除第一个之外的所有重复项
			for i := 1; i < len(ids); i++ {
				err := manager.Delete(ctx, ids[i])
				if err != nil {
					return fmt.Errorf("failed to delete duplicate item %s: %w", ids[i], err)
				}
			}
		}
	}

	return nil
}

// CategorizeStrategy 分类策略 - 根据内容自动分类记忆项
type CategorizeStrategy struct {
	CategoryRules map[string][]string // 分类规则：类别 -> 关键词列表
}

func NewCategorizeStrategy(categoryRules map[string][]string) *CategorizeStrategy {
	return &CategorizeStrategy{
		CategoryRules: categoryRules,
	}
}

func (s *CategorizeStrategy) Name() string {
	return "categorize"
}

func (s *CategorizeStrategy) Execute(ctx context.Context, manager Manager) error {
	// 获取所有记忆项
	items, err := manager.List(ctx, &ListOptions{})
	if err != nil {
		return fmt.Errorf("failed to list items for categorization: %w", err)
	}

	// 为每个记忆项应用分类规则
	for _, item := range items {
		tags := item.Tags
		newTags := s.classifyContent(item.Content, tags)
		
		// 如果标签有变化，更新项目
		if len(newTags) != len(tags) {
			changed := false
			for i, tag := range newTags {
				if i >= len(tags) || tags[i] != tag {
					changed = true
					break
				}
			}
			if changed {
				item.Tags = newTags
				err := manager.Update(ctx, item)
				if err != nil {
					return fmt.Errorf("failed to update categorized item %s: %w", item.ID, err)
				}
			}
		}
	}

	return nil
}

// classifyContent 根据内容和现有规则分类
func (s *CategorizeStrategy) classifyContent(content string, existingTags []string) []string {
	tagSet := make(map[string]bool)
	
	// 添加现有的标签
	for _, tag := range existingTags {
		tagSet[tag] = true
	}

	// 根据规则添加新标签
	contentLower := strings.ToLower(content)
	for category, keywords := range s.CategoryRules {
		for _, keyword := range keywords {
			if strings.Contains(contentLower, strings.ToLower(keyword)) {
				tagSet[category] = true
				break
			}
		}
	}

	// 转换回切片
	tags := make([]string, 0, len(tagSet))
	for tag := range tagSet {
		tags = append(tags, tag)
	}

	return tags
}

// CompressBySummaryStrategy 通过摘要压缩策略 - 生成长记忆项的摘要
type CompressBySummaryStrategy struct {
	MaxLength int // 压缩后的最大长度
}

func NewCompressBySummaryStrategy(maxLength int) *CompressBySummaryStrategy {
	return &CompressBySummaryStrategy{
		MaxLength: maxLength,
	}
}

func (s *CompressBySummaryStrategy) Name() string {
	return fmt.Sprintf("compress_by_summary_%d", s.MaxLength)
}

func (s *CompressBySummaryStrategy) Execute(ctx context.Context, manager Manager) error {
	// 获取所有记忆项
	items, err := manager.List(ctx, &ListOptions{})
	if err != nil {
		return fmt.Errorf("failed to list items for compression: %w", err)
	}

	// 压缩过长的记忆项
	for _, item := range items {
		if len(item.Content) > s.MaxLength {
			// 简化的摘要逻辑（实际应使用AI模型生成摘要）
			summary := s.generateSummary(item.Content, s.MaxLength)
			
			// 更新内容为摘要
			originalContent := item.Content
			item.Content = summary
			item.Metadata["original_content_length"] = len(originalContent)
			item.Metadata["was_compressed"] = true
			
			err := manager.Update(ctx, item)
			if err != nil {
				return fmt.Errorf("failed to update compressed item %s: %w", item.ID, err)
			}
		}
	}

	return nil
}

// generateSummary 生成内容摘要（简化版）
func (s *CompressBySummaryStrategy) generateSummary(content string, maxLength int) string {
	if len(content) <= maxLength {
		return content
	}
	
	// 简单截断（实际应实现智能摘要）
	// 找到最后一个空格以避免截断单词
	truncatePoint := maxLength - 3 // 为"..."留空间
	if truncatePoint < 0 {
		truncatePoint = 0
	}
	
	summary := content[:truncatePoint]
	lastSpace := strings.LastIndex(summary, " ")
	if lastSpace > 0 {
		summary = summary[:lastSpace]
	}
	
	return summary + "..."
}

// MergeSimilarVectorsStrategy 合并向量策略 - 合并相似的向量表示
type MergeSimilarVectorsStrategy struct {
	Threshold float64 // 向量相似度阈值
}

func NewMergeSimilarVectorsStrategy(threshold float64) *MergeSimilarVectorsStrategy {
	return &MergeSimilarVectorsStrategy{
		Threshold: threshold,
	}
}

func (s *MergeSimilarVectorsStrategy) Name() string {
	return fmt.Sprintf("merge_similar_vectors_%v", s.Threshold)
}

func (s *MergeSimilarVectorsStrategy) Execute(ctx context.Context, manager Manager) error {
	// 这个策略需要访问向量存储，可能需要额外的接口
	// 简化实现，实际应结合向量存储的具体实现
	return nil
}

// AgeBasedForgetStrategy 基于年龄的遗忘策略 - 删除超过指定时间的记忆
type AgeBasedForgetStrategy struct {
	MaxAge time.Duration
}

func NewAgeBasedForgetStrategy(maxAge time.Duration) *AgeBasedForgetStrategy {
	return &AgeBasedForgetStrategy{
		MaxAge: maxAge,
	}
}

func (s *AgeBasedForgetStrategy) Name() string {
	return fmt.Sprintf("age_based_forget_%v", s.MaxAge)
}

func (s *AgeBasedForgetStrategy) ShouldForget(item *Item) bool {
	return time.Since(item.CreatedAt) > s.MaxAge
}

// TimeExpirationForgetStrategy 基于时间过期的遗忘策略 - 针对短期上下文记忆
type TimeExpirationForgetStrategy struct {
	MaxAge time.Duration // 最大存活时间
}

func NewTimeExpirationForgetStrategy(maxAge time.Duration) *TimeExpirationForgetStrategy {
	return &TimeExpirationForgetStrategy{
		MaxAge: maxAge,
	}
}

func (s *TimeExpirationForgetStrategy) Name() string {
	return fmt.Sprintf("time_expiration_forget_%v", s.MaxAge)
}

func (s *TimeExpirationForgetStrategy) ShouldForget(item *Item) bool {
	// 针对短期上下文记忆：时间过期（几分钟~几小时）
	if item.MemoryType == ShortTermContext {
		// 如果设置了过期时间，检查是否过期
		if item.Expiration != nil {
			return time.Now().After(*item.Expiration)
		}
		// 如果没有设置过期时间，根据创建时间判断
		return time.Since(item.CreatedAt) > s.MaxAge
	}
	return false
}

// LowConfidenceForgetStrategy 低置信度快速衰减遗忘策略 - 针对LLM推理得出的假设
type LowConfidenceForgetStrategy struct {
	MinConfidence float64   // 最小置信度阈值
	MaxAge        time.Duration // 最大存活时间
}

func NewLowConfidenceForgetStrategy(minConfidence float64, maxAge time.Duration) *LowConfidenceForgetStrategy {
	return &LowConfidenceForgetStrategy{
		MinConfidence: minConfidence,
		MaxAge:        maxAge,
	}
}

func (s *LowConfidenceForgetStrategy) Name() string {
	return fmt.Sprintf("low_confidence_forget_conf_%v_age_%v", s.MinConfidence, s.MaxAge)
}

func (s *LowConfidenceForgetStrategy) ShouldForget(item *Item) bool {
	// 针对LLM推理得出的假设：低置信度 + 快速衰减
	if item.MemoryType == LLMInference {
		// 如果置信度低于阈值，立即遗忘
		if item.Confidence < s.MinConfidence {
			return true
		}
		// 或者即使置信度较高，如果超过最大存活时间也遗忘
		return time.Since(item.CreatedAt) > s.MaxAge
	}
	return false
}

// SensitiveDataForgetStrategy 敏感信息遗忘策略 - 强制时间过期 + 用户可控删除
type SensitiveDataForgetStrategy struct {
	MaxAge time.Duration // 最大存活时间
}

func NewSensitiveDataForgetStrategy(maxAge time.Duration) *SensitiveDataForgetStrategy {
	return &SensitiveDataForgetStrategy{
		MaxAge: maxAge,
	}
}

func (s *SensitiveDataForgetStrategy) Name() string {
	return fmt.Sprintf("sensitive_data_forget_%v", s.MaxAge)
}

func (s *SensitiveDataForgetStrategy) ShouldForget(item *Item) bool {
	// 针对敏感/隐私信息：强制时间过期 + 用户可控删除
	if item.IsSensitive {
		// 检查是否设置了过期时间
		if item.Expiration != nil {
			return time.Now().After(*item.Expiration)
		}
		// 否则根据创建时间判断
		return time.Since(item.CreatedAt) > s.MaxAge
	}
	return false
}

// HighFrequencyForgetStrategy 高频访问保持策略 - 保留 + 提升重要性
// 注意：这个策略实际上不遗忘，而是识别高频访问的记忆
type HighFrequencyForgetStrategy struct {
	MinAccessCount int // 最小访问次数阈值
}

func NewHighFrequencyForgetStrategy(minAccessCount int) *HighFrequencyForgetStrategy {
	return &HighFrequencyForgetStrategy{
		MinAccessCount: minAccessCount,
	}
}

func (s *HighFrequencyForgetStrategy) Name() string {
	return fmt.Sprintf("high_frequency_keep_%v", s.MinAccessCount)
}

func (s *HighFrequencyForgetStrategy) ShouldForget(item *Item) bool {
	// 高频访问记忆不应该被遗忘，所以总是返回false
	// 这个策略的作用是在其他策略中识别出这些记忆并给予特殊处理
	if item.AccessCount >= s.MinAccessCount {
		// 标记为高频访问记忆类型
		item.MemoryType = FrequentAccess
		// 提升重要性
		if item.Importance < 0.8 {
			item.Importance = 0.8
		}
	}
	return false
}

// ExplicitFactConflictStrategy 显式声明事实冲突更新策略
type ExplicitFactConflictStrategy struct {
	MaxAge time.Duration // 事实的最大存活时间
}

func NewExplicitFactConflictStrategy(maxAge time.Duration) *ExplicitFactConflictStrategy {
	return &ExplicitFactConflictStrategy{
		MaxAge: maxAge,
	}
}

func (s *ExplicitFactConflictStrategy) Name() string {
	return fmt.Sprintf("explicit_fact_conflict_%v", s.MaxAge)
}

func (s *ExplicitFactConflictStrategy) ShouldForget(item *Item) bool {
	// 针对用户显式声明的事实：高重要性 + 冲突驱动更新
	// 通常这类记忆不应该被遗忘，除非有冲突或过期
	if item.MemoryType == ExplicitFact {
		// 在实际应用中，这可能需要更复杂的冲突检测逻辑
		// 这里简化处理：如果超过了最大存活时间且重要性降低，则考虑遗忘
		return time.Since(item.CreatedAt) > s.MaxAge && item.Importance < 0.5
	}
	return false
}

// calculateSimilarity 计算两个字符串的相似度（简化版Jaccard相似度）
func calculateSimilarity(s1, s2 string) float64 {
	words1 := strings.Fields(strings.ToLower(s1))
	words2 := strings.Fields(strings.ToLower(s2))

	set1 := make(map[string]bool)
	set2 := make(map[string]bool)

	for _, word := range words1 {
		set1[word] = true
	}
	for _, word := range words2 {
		set2[word] = true
	}

	intersection := 0
	union := len(set2)

	for word := range set1 {
		if set2[word] {
			intersection++
		} else {
			union++
		}
	}

	if union == 0 {
		return 1.0 // 两个集合都为空，认为完全相似
	}

	return float64(intersection) / float64(union)
}