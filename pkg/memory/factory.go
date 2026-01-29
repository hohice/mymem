package memory

import (
	"github.com/hohice/memself/internal/storage/filestore"
	"github.com/hohice/memself/pkg/vector"
	"github.com/hohice/memself/internal/tree"
	"time"
)

// NewDefaultManager 创建默认的记忆管理器实例
func NewDefaultManager(
	memoryStore *filestore.MemoryStore,
	vectorStore *vector.Store,
	treeManager *tree.Manager,
) *FileManager {
	return NewFileManager(memoryStore, vectorStore, treeManager)
}

// NewForgetStrategy 创建遗忘策略实例
func NewForgetStrategy(strategyType string, params map[string]interface{}) ForgetStrategy {
	switch strategyType {
	case "age_based":
		maxAge, ok := params["max_age"].(time.Duration)
		if !ok {
			maxAge = 24 * time.Hour // 默认24小时
		}
		return NewAgeBasedForgetStrategy(maxAge)
	case "time_expiration":
		maxAge, ok := params["max_age"].(time.Duration)
		if !ok {
			maxAge = 2 * time.Hour // 默认2小时
		}
		return NewTimeExpirationForgetStrategy(maxAge)
	case "low_confidence":
		minConfidence, ok := params["min_confidence"].(float64)
		if !ok {
			minConfidence = 0.5
		}
		maxAge, ok := params["max_age"].(time.Duration)
		if !ok {
			maxAge = 1 * time.Hour
		}
		return NewLowConfidenceForgetStrategy(minConfidence, maxAge)
	case "sensitive_data":
		maxAge, ok := params["max_age"].(time.Duration)
		if !ok {
			maxAge = 7 * 24 * time.Hour // 默认7天
		}
		return NewSensitiveDataForgetStrategy(maxAge)
	case "high_frequency":
		minAccessCount, ok := params["min_access_count"].(int)
		if !ok {
			minAccessCount = 10 // 默认10次访问
		}
		return NewHighFrequencyForgetStrategy(minAccessCount)
	case "explicit_fact_conflict":
		maxAge, ok := params["max_age"].(time.Duration)
		if !ok {
			maxAge = 30 * 24 * time.Hour // 默认30天
		}
		return NewExplicitFactConflictStrategy(maxAge)
	default:
		// 默认使用基于年龄的遗忘策略
		return NewAgeBasedForgetStrategy(24 * time.Hour)
	}
}

// NewOrganizeStrategy 创建整理策略实例
func NewOrganizeStrategy(strategyType string, params map[string]interface{}) OrganizeStrategy {
	switch strategyType {
	case "consolidate":
		threshold, ok := params["threshold"].(float64)
		if !ok {
			threshold = 0.8
		}
		return NewConsolidateStrategy(threshold)
	case "deduplicate":
		exactMatch, ok := params["exact_match"].(bool)
		if !ok {
			exactMatch = false
		}
		return NewDeduplicateStrategy(exactMatch)
	case "categorize":
		categoryRules, ok := params["category_rules"].(map[string][]string)
		if !ok {
			categoryRules = make(map[string][]string)
		}
		return NewCategorizeStrategy(categoryRules)
	default:
		// 默认使用去重策略
		return NewDeduplicateStrategy(false)
	}
}

// NewCompressStrategy 创建压缩策略实例
func NewCompressStrategy(strategyType string, params map[string]interface{}) CompressStrategy {
	switch strategyType {
	case "by_summary":
		maxLength, ok := params["max_length"].(int)
		if !ok {
			maxLength = 1000 // 默认1000字符
		}
		return NewCompressBySummaryStrategy(maxLength)
	case "merge_vectors":
		threshold, ok := params["threshold"].(float64)
		if !ok {
			threshold = 0.9
		}
		return NewMergeSimilarVectorsStrategy(threshold)
	default:
		// 默认使用摘要压缩
		return NewCompressBySummaryStrategy(1000)
	}
}