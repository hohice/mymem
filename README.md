# MemSelf - Personal Memory System

MemSelf 是一个个人记忆系统，旨在帮助用户存储、组织和检索他们的知识和经验。

## 架构概览

MemSelf 采用模块化设计，包含以下核心组件：

- **Config**: 配置管理模块
- **AI**: AI 客户端抽象层（支持 Ollama、OpenAI、OpenRouter 等）
- **Vector**: 向量存储和检索模块
- **Filestore**: 基于文件的存储系统
- **Tree**: 知识树管理器
- **Skill**: 技能管理系统
- **Encoding**: 记忆编码和处理管道
- **Ingestion**: 文件导入处理模块
- **Retrieval**: 上下文工程管理器（提示词模板、版本控制、A/B测试、智能提示词改写）
- **Memory**: 统一记忆管理模块（整理、压缩、遗忘功能）

## 数据存储

所有数据都以人类可读的文件格式存储在 `~/.memself/` 目录下：

- 配置: `~/.memself/config.yaml`
- 记忆: `~/.memself/memories/*.json`
- 技能: `~/.memself/skills/*.yaml`
- 知识树: `~/.memself/knowledge_tree/*.json`
- 向量: `~/.memself/vectors/*.json`
- 提示词模板: `~/.memself/prompt_templates/*.json`
- 提示词版本: `~/.memself/prompt_versions/*.json`
- A/B测试配置: `~/.memself/ab_tests/*.json`
- 评估日志: `~/.memself/evaluation_logs/*.json`
- 建议数据: `~/.memself/suggestions/*.json`
- 投票数据: `~/.memself/suggestion_votes/*.json`

## 特性

1. **本地存储**: 所有数据都存储在本地，不依赖外部数据库
2. **多 AI 提供商支持**: 支持 Ollama（本地）、OpenAI、OpenRouter 及其他 OpenAI API 兼容服务
3. **原子写入**: 所有文件写入都是原子操作（写入临时文件再重命名）
4. **向量化检索**: 支持基于向量相似性的语义检索
5. **知识分类**: 自动将记忆分类到知识树中
6. **技能系统**: 可扩展的技能框架，支持自动化任务
7. **多协议接入**: 支持 HTTP、MCP (Model Context Protocol) 和 A2A (Agent-to-Agent) 协议
8. **记忆管理**: 支持添加、搜索和删除记忆
9. **高级记忆管理**: 支持记忆数据的整理、压缩和遗忘功能
10. **批量导入**: 支持从目录批量导入 Markdown 和 PDF 文件
11. **公共工具库**: 提供字符串处理等通用工具函数
12. **上下文工程管理**: 提供提示词模板、版本控制、A/B测试和效果评估功能
13. **智能提示词改写**: 基于AI分析和团队反馈，自动优化提示词质量
14. **记忆类型管理**: 支持多种记忆类型（短期上下文、显式事实、LLM推断、敏感信息、高频访问等）
15. **遗忘策略**: 实现多种遗忘策略（时间过期、低置信度衰减、敏感数据处理等）
16. **配置驱动**: 通过配置文件灵活控制各项功能行为
17. **目录自动创建**: 自动创建所需的目录结构

## 依赖

- Go 1.22+

### AI 提供商选项

MemSelf 支持多种 AI 提供商：

- **Ollama** (默认): 本地运行的开源模型，需要安装 Ollama 服务器 (localhost:11434)
- **OpenAI**: OpenAI API (需要 API 密钥)
- **OpenRouter**: OpenRouter API (需要 API 密钥)
- **其他**: 任何 OpenAI API 兼容的服务

配置示例：

```yaml
ollama_model: llama3.2
embedding_model: nomic-embed-text
root_categories:
  - work
  - personal
  - learning
data_root_dir: /Users/yourusername/.memself
ai_provider: ollama  # 可选: ollama, openai, openrouter
ai_base_url: http://localhost:11434  # Ollama 默认地址
ai_key: ""  # 仅在使用 OpenAI 或 OpenRouter 时需要
ai_timeout: 120
# 记忆管理配置
memory_retention_days: 365
auto_cleanup_enabled: true
max_memory_size: 10485760
default_memory_types:
  - "general"
  - "short_term_context"
  - "explicit_fact"
memory_compression: true
vector_index_dir: "~/.memself/vectors"
memory_backup_dir: "~/.memself/backup"
enable_forgetting: true
forgetting_strategy: "age_based"
# 上下文工程管理配置
context_engineering_enabled: true
prompt_template_dir: "~/.memself/prompt_templates"
prompt_version_dir: "~/.memself/prompt_versions"
ab_test_config_dir: "~/.memself/ab_tests"
evaluation_log_dir: "~/.memself/evaluation_logs"
```

要切换到不同的提供商，请更新配置文件中的 `ai_provider`、`ai_base_url` 和 `ai_key` 字段。

## 安装和使用

### 构建项目

```bash
# 克隆仓库
git clone https://github.com/hohice/memself.git
cd memself

# 使用 Make 构建项目
make build

# 或者直接构建
go build -o bin/memself ./cmd/memself/main.go

# 使用 Make 运行
make run

# 或者直接运行
go run ./cmd/memself/main.go
```

### 运行

```bash
# 显示帮助信息
./bin/memself

# 添加记忆
./bin/memself ingest --text "今天我学习了如何使用MemSelf"
./bin/memself ingest --text "学习笔记" --source "book" --tags "study,learning"

# 从目录批量导入文件
./bin/memself ingest --directory "/path/to/docs" --recursive
./bin/memself ingest --directory "/path/to/docs" --no-recursive  # 非递归导入

# 搜索记忆
./bin/memself search "学习"
./bin/memself search "学习" --top-k 5

# 删除记忆
./bin/memself delete mem_123456789

# 管理记忆数据
./bin/memself memory stats                        # 查看记忆统计数据
./bin/memself memory organize                     # 整理记忆数据
./bin/memself memory compress --ratio 0.5         # 压缩记忆数据
./bin/memself memory forget --strategy age-based --days 365  # 遗忘旧记忆

# 列出所有技能
./bin/memself list-skills

# 导出技能
./bin/memself export-skill my-skill --format claude --output /path/to/output

# 导入技能
./bin/memself import-skill --input /path/to/skill.claude --format claude

# 重建索引
./bin/memself rebuild-index

# 启动服务器
./bin/memself server --http :8080
./bin/memself server --http :8080 --mcp :9090 --a2a :9091

# 获取特定命令的帮助
./bin/memself ingest --help
./bin/memself search --help
./bin/memself delete --help
./bin/memself memory --help
./bin/memself server --help
```

### HTTP API

MemSelf 提供 RESTful API 接口：

- **基础路径**: `http://localhost:8080/api/v1`
- **记忆接口**:
  - `POST /memory/ingest` - 添加记忆
  - `POST /memory/search` - 搜索记忆
  - `DELETE /memory/:id` - 删除指定ID的记忆
- **技能接口**:
  - `GET /skill` - 列出技能
  - `POST /skill/export` - 导出技能
  - `POST /skill/import` - 导入技能
- **索引接口**:
  - `POST /index/rebuild` - 重建索引
- **记忆管理接口**:
  - `GET /memory/stats` - 获取记忆统计
  - `POST /memory/organize` - 整理记忆
  - `POST /memory/compress` - 压缩记忆
  - `POST /memory/forget` - 遗忘记忆

### MCP (Model Context Protocol) 接口

MemSelf 支持 MCP 协议，提供以下方法：

- `memself/ingest` - 添加记忆
- `memself/search` - 搜索记忆
- `memself/delete_memory` - 删除记忆
- `memself/list_skills` - 列出技能
- `memself/export_skill` - 导出技能
- `memself/import_skill` - 导入技能
- `memself/rebuild_index` - 重建索引
- `memself/memory_stats` - 获取记忆统计
- `memself/memory_organize` - 整理记忆
- `memself/memory_compress` - 压缩记忆
- `memself/memory_forget` - 遗忘记忆

### A2A (Agent-to-Agent) 接口

MemSelf 支持 A2A 协议，用于代理间通信：

- `action: "ingest"` - 添加记忆
- `action: "search"` - 搜索记忆
- `action: "delete_memory"` - 删除记忆
- `action: "organize_memory"` - 整理记忆
- `action: "compress_memory"` - 压缩记忆
- `action: "forget_memory"` - 遗忘记忆
- `action: "list_skills"` - 列出技能
- `action: "export_skill"` - 导出技能
- `action: "import_skill"` - 导入技能
- `action: "rebuild_index"` - 重建索引
- `action: "memory_stats"` - 获取记忆统计
- `action: "memory_organize"` - 整理记忆
- `action: "memory_compress"` - 压缩记忆
- `action: "memory_forget"` - 遗忘记忆

## 设计原则

- 纯 Go 实现，无 CGO 依赖
- 所有数据持久化为标准文件格式
- 无网络调用（除了 Ollama 本地服务）
- 原子文件写入操作
- 明确的错误处理
- 模块化设计，便于扩展和维护
- 配置驱动，灵活性强

## 贡献

欢迎提交 Issue 和 Pull Request 来帮助改进 MemSelf！

请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 了解贡献指南，以及 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) 了解我们的行为准则。

## 许可证

MIT License