package memory

import (
	"context"
	"time"
)

// MemoryType 记忆类型枚举
type MemoryType string

const (
	// 短期上下文记忆 - 临时的上下文信息
	ShortTermContext MemoryType = "short_term_context"
	
	// 用户显式声明的事实 - 重要的事实信息
	ExplicitFact MemoryType = "explicit_fact"
	
	// LLM推理得出的假设 - AI生成的假设
	LLMInference MemoryType = "llm_inference"
	
	// 敏感/隐私信息 - 需要特别保护的信息
	SensitiveInfo MemoryType = "sensitive_info"
	
	// 高频访问记忆 - 经常被访问的重要记忆
	FrequentAccess MemoryType = "frequent_access"
	
	// 一般记忆 - 默认类型
	General MemoryType = "general"
)

// Item 表示记忆项的结构
type Item struct {
	ID            string    `json:"id"`
	Content       string    `json:"content"`
	Source        string    `json:"source"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	KnowledgePath []string  `json:"knowledge_path"`
	Tags          []string  `json:"tags"`
	Importance    float64   `json:"importance"` // 重要性评分，用于遗忘算法
	LastAccessed  time.Time `json:"last_accessed"` // 最后访问时间
	Metadata      map[string]interface{} `json:"metadata"` // 额外元数据
	MemoryType    MemoryType `json:"memory_type"` // 记忆类型
	Confidence    float64   `json:"confidence"` // 置信度
	Expiration    *time.Time `json:"expiration,omitempty"` // 过期时间
	IsSensitive   bool      `json:"is_sensitive"` // 是否为敏感信息
	AccessCount   int       `json:"access_count"` // 访问次数
}

// Manager 记忆管理器接口，提供统一的记忆管理功能
type Manager interface {
	// 基础 CRUD 操作
	Create(ctx context.Context, item *Item) error
	Get(ctx context.Context, id string) (*Item, error)
	Update(ctx context.Context, item *Item) error
	Delete(ctx context.Context, id string) error
	
	// 批量操作
	List(ctx context.Context, opts *ListOptions) ([]*Item, error)
	BatchCreate(ctx context.Context, items []*Item) error
	BatchUpdate(ctx context.Context, items []*Item) error
	BatchDelete(ctx context.Context, ids []string) error
	
	// 搜索和过滤
	Search(ctx context.Context, query string, opts *SearchOptions) ([]*Item, error)
	FindByTags(ctx context.Context, tags []string, opts *ListOptions) ([]*Item, error)
	FindByPath(ctx context.Context, path []string, opts *ListOptions) ([]*Item, error)
	FindByType(ctx context.Context, memoryType MemoryType, opts *ListOptions) ([]*Item, error)
	
	// 整理功能
	Organize(ctx context.Context, strategy OrganizeStrategy) error
	
	// 压缩功能
	Compress(ctx context.Context, strategy CompressStrategy) error
	
	// 遗忘功能
	Forget(ctx context.Context, strategy ForgetStrategy) error
	
	// 统计信息
	GetStats(ctx context.Context) (*Stats, error)
	
	// 数据维护
	Cleanup(ctx context.Context) error
	Close() error
}

// ListOptions 列表查询选项
type ListOptions struct {
	Page     int
	PageSize int
	SortBy   string // "created_at", "updated_at", "importance", "accessed_at", "access_count"
	SortDesc bool
	Filters  map[string]interface{}
}

// SearchOptions 搜索选项
type SearchOptions struct {
	ListOptions
	ExactMatch   bool
	MinScore     float64
	MaxResults   int
	IncludeTags  []string
	ExcludeTags  []string
	DateRange    *DateRange
}

// DateRange 日期范围
type DateRange struct {
	Start time.Time
	End   time.Time
}

// OrganizeStrategy 整理策略
type OrganizeStrategy interface {
	Name() string
	Execute(ctx context.Context, manager Manager) error
}

// CompressStrategy 压缩策略
type CompressStrategy interface {
	Name() string
	Execute(ctx context.Context, manager Manager) error
}

// ForgetStrategy 遗忘策略
type ForgetStrategy interface {
	Name() string
	ShouldForget(item *Item) bool
}

// Stats 统计信息
type Stats struct {
	TotalCount     int
	TotalSize      int64
	OldestMemory   time.Time
	NewestMemory   time.Time
	TagDistribution map[string]int
	PathDistribution map[string]int
	TypeDistribution map[MemoryType]int
	AvgImportance  float64
	AvgConfidence  float64
}