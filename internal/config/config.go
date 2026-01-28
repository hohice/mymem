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
		}

		err = saveDefaultConfig(configPath, defaultConfig)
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

	return &config, nil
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

	return nil
}
