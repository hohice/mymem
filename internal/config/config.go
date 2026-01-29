package config

import (
	"os"
	"path/filepath"

	"github.com/goccy/go-yaml"
	"github.com/rs/zerolog/log"
)

// Config 定义用户配置结构
type Config struct {
	OllamaModel    string   `yaml:"ollama_model"`
	EmbeddingModel string   `yaml:"embedding_model"`
	RootCategories []string `yaml:"root_categories"`
	DataRootDir    string   `yaml:"data_root_dir"`
	AIProvider     string   `yaml:"ai_provider"`
	AIBaseURL      string   `yaml:"ai_base_url"`
	AIKey          string   `yaml:"ai_key"`
	AITimeout      int      `yaml:"ai_timeout"`

	// 记忆管理相关配置
	MemoryRetentionDays int      `yaml:"memory_retention_days"` // 记忆保留天数
	AutoCleanupEnabled  bool     `yaml:"auto_cleanup_enabled"`  // 是否启用自动清理
	MaxMemorySize       int64    `yaml:"max_memory_size"`       // 最大记忆大小（字节）
	DefaultMemoryTypes  []string `yaml:"default_memory_types"`  // 默认记忆类型
	MemoryCompression   bool     `yaml:"memory_compression"`    // 是否启用记忆压缩
	VectorIndexDir      string   `yaml:"vector_index_dir"`      // 向量索引目录
	MemoryBackupDir     string   `yaml:"memory_backup_dir"`     // 记忆备份目录
	EnableForgetting    bool     `yaml:"enable_forgetting"`     // 是否启用遗忘功能
	ForgettingStrategy  string   `yaml:"forgetting_strategy"`   // 遗忘策略

	// 上下文工程管理相关配置
	ContextEngineeringEnabled bool   `yaml:"context_engineering_enabled"` // 是否启用上下文工程管理
	PromptTemplateDir         string `yaml:"prompt_template_dir"`         // 提示词模板存储目录
	PromptVersionDir          string `yaml:"prompt_version_dir"`          // 提示词版本存储目录
	ABTestConfigDir           string `yaml:"ab_test_config_dir"`          // A/B测试配置存储目录
	EvaluationLogDir          string `yaml:"evaluation_log_dir"`          // 评估日志存储目录
}

// LoadConfig 从 ~/.memself/config.yaml 加载配置
func LoadConfig() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configPath := filepath.Join(homeDir, ".memself", "config.yaml")

	// 检查配置文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// 如果不存在，创建默认配置
		defaultConfig := &Config{
			OllamaModel:    "llama3.2",
			EmbeddingModel: "nomic-embed-text",
			RootCategories: []string{"work", "personal", "learning"},
			DataRootDir:    filepath.Join(homeDir, ".memself"),
			AIProvider:     "ollama",
			AIBaseURL:      "http://localhost:11434",
			AIKey:          "",
			AITimeout:      120,

			// 记忆管理相关配置
			MemoryRetentionDays: 365,              // 默认保留一年
			AutoCleanupEnabled:  true,             // 启用自动清理
			MaxMemorySize:       1024 * 1024 * 10, // 10MB
			DefaultMemoryTypes:  []string{"general", "short_term_context", "explicit_fact"},
			MemoryCompression:   true, // 启用记忆压缩
			VectorIndexDir:      filepath.Join(homeDir, ".memself", "vectors"),
			MemoryBackupDir:     filepath.Join(homeDir, ".memself", "backup"),
			EnableForgetting:    true,        // 启用遗忘功能
			ForgettingStrategy:  "age_based", // 默认遗忘策略

			// 上下文工程管理相关配置
			ContextEngineeringEnabled: true, // 启用上下文工程管理
			PromptTemplateDir:         filepath.Join(homeDir, ".memself", "prompt_templates"),
			PromptVersionDir:          filepath.Join(homeDir, ".memself", "prompt_versions"),
			ABTestConfigDir:           filepath.Join(homeDir, ".memself", "ab_tests"),
			EvaluationLogDir:          filepath.Join(homeDir, ".memself", "evaluation_logs"),
		}

		err = saveDefaultConfig(configPath, defaultConfig)
		if err != nil {
			return nil, err
		}

		// 创建必要的子目录
		err = defaultConfig.CreateRequiredDirs()
		if err != nil {
			return nil, err
		}

		return defaultConfig, nil
	}

	// 读取现有配置
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	// 验证路径
	if config.DataRootDir == "" {
		config.DataRootDir = filepath.Join(homeDir, ".memself")
	}

	// 设置默认值（如果未设置）
	if config.MemoryRetentionDays == 0 {
		config.MemoryRetentionDays = 365
	}
	if config.VectorIndexDir == "" {
		config.VectorIndexDir = filepath.Join(config.DataRootDir, "vectors")
	}
	if config.MemoryBackupDir == "" {
		config.MemoryBackupDir = filepath.Join(config.DataRootDir, "backup")
	}
	if config.DefaultMemoryTypes == nil || len(config.DefaultMemoryTypes) == 0 {
		config.DefaultMemoryTypes = []string{"general", "short_term_context", "explicit_fact"}
	}
	if config.ForgettingStrategy == "" {
		config.ForgettingStrategy = "age_based"
	}

	// 设置上下文工程管理的默认值（如果未设置）
	if config.PromptTemplateDir == "" {
		config.PromptTemplateDir = filepath.Join(config.DataRootDir, "prompt_templates")
	}
	if config.PromptVersionDir == "" {
		config.PromptVersionDir = filepath.Join(config.DataRootDir, "prompt_versions")
	}
	if config.ABTestConfigDir == "" {
		config.ABTestConfigDir = filepath.Join(config.DataRootDir, "ab_tests")
	}
	if config.EvaluationLogDir == "" {
		config.EvaluationLogDir = filepath.Join(config.DataRootDir, "evaluation_logs")
	}

	// 创建必要的子目录
	err = config.CreateRequiredDirs()
	if err != nil {
		return nil, err
	}

	return &config, nil
}

// CreateRequiredDirs 创建配置所需的所有目录
func (c *Config) CreateRequiredDirs() error {
	dirs := []string{
		c.DataRootDir,                                  // 主数据目录
		filepath.Join(c.DataRootDir, "memories"),       // 记忆存储目录
		filepath.Join(c.DataRootDir, "skills"),         // 技能存储目录
		filepath.Join(c.DataRootDir, "knowledge_tree"), // 知识树存储目录
		c.VectorIndexDir,                               // 向量索引目录
		filepath.Join(c.DataRootDir, "models"),         // 模型存储目录
		filepath.Join(c.DataRootDir, "cache"),          // 缓存目录
		filepath.Join(c.DataRootDir, "logs"),           // 日志目录
		c.MemoryBackupDir,                              // 记忆备份目录
		filepath.Join(c.DataRootDir, "temp"),           // 临时文件目录
		c.PromptTemplateDir,                            // 提示词模板目录
		c.PromptVersionDir,                             // 提示词版本目录
		c.ABTestConfigDir,                              // A/B测试配置目录
		c.EvaluationLogDir,                             // 评估日志目录
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Error().Err(err).Str("dir", dir).Msg("Failed to create directory")
			return err
		}
		log.Info().Str("dir", dir).Msg("Directory checked/created successfully")
	}

	return nil
}

// saveDefaultConfig 保存默认配置到文件
func saveDefaultConfig(configPath string, config *Config) error {
	// 创建目录
	dir := filepath.Dir(configPath)
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		log.Error().Err(err).Str("dir", dir).Msg("Failed to create config directory")
		return err
	}

	// 序列化配置
	data, err := yaml.Marshal(config)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal config")
		return err
	}

	// 原子写入：先写入临时文件，然后重命名
	tempFile := configPath + ".tmp"
	err = os.WriteFile(tempFile, data, 0644)
	if err != nil {
		log.Error().Err(err).Str("temp_file", tempFile).Msg("Failed to write temp config file")
		return err
	}

	// 重命名临时文件为正式文件（原子操作）
	err = os.Rename(tempFile, configPath)
	if err != nil {
		log.Error().Err(err).Str("temp_file", tempFile).Str("config_path", configPath).Msg("Failed to rename temp config file")
		// 尝试清理临时文件
		os.Remove(tempFile)
		return err
	}

	log.Info().Str("config_path", configPath).Msg("Created default config file")
	return nil
}

// ValidatePaths 验证配置中的路径
func (c *Config) ValidatePaths() error {
	// 验证数据根目录是否存在，如果不存在则创建
	if _, err := os.Stat(c.DataRootDir); os.IsNotExist(err) {
		err = os.MkdirAll(c.DataRootDir, 0755)
		if err != nil {
			return err
		}
	}

	// 创建所有必需的子目录
	return c.CreateRequiredDirs()
}
