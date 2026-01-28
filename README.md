# MemSelf - Personal Memory System

MemSelf 是一个个人记忆系统，旨在帮助用户存储、组织和检索他们的知识和经验。

## 架构概览

MemSelf 采用模块化设计，包含以下核心组件：

- **Config**: 配置管理模块
- **Ollama**: 与 Ollama 服务交互的客户端
- **Vector**: 向量存储和检索模块
- **Filestore**: 基于文件的存储系统
- **Tree**: 知识树管理器
- **Skill**: 技能管理系统
- **Encoding**: 记忆编码和处理管道

## 数据存储

所有数据都以人类可读的文件格式存储在 `~/.memself/` 目录下：

- 配置: `~/.memself/config.yaml`
- 记忆: `~/.memself/memories/*.json`
- 技能: `~/.memself/skills/*.yaml`
- 知识树: `~/.memself/knowledge_tree/*.json`
- 向量: `~/.memself/vectors/*.json`

## 特性

1. **本地存储**: 所有数据都存储在本地，不依赖外部数据库
2. **原子写入**: 所有文件写入都是原子操作（写入临时文件再重命名）
3. **向量化检索**: 支持基于向量相似性的语义检索
4. **知识分类**: 自动将记忆分类到知识树中
5. **技能系统**: 可扩展的技能框架，支持自动化任务

## 依赖

- Ollama 服务器 (localhost:11434)
- Go 1.22+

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
./memself

# 添加记忆
./memself ingest --text "今天我学习了如何使用MemSelf"

# 搜索记忆
./memself search "学习"

# 列出所有技能
./memself list-skills

# 重建索引
./memself rebuild-index

# 获取特定命令的帮助
./memself ingest --help
./memself search --help
```

## 设计原则

- 纯 Go 实现，无 CGO 依赖
- 所有数据持久化为标准文件格式
- 无网络调用（除了 Ollama 本地服务）
- 原子文件写入操作
- 明确的错误处理

## 贡献

欢迎提交 Issue 和 Pull Request 来帮助改进 MemSelf！

请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 了解贡献指南，以及 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) 了解我们的行为准则。

## 许可证

MIT License