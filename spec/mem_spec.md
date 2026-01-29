# 遗忘功能实现

实现记忆类型划分和遗忘策略

| 记忆类型 | 遗忘策略 |
|---------|----------|
| 短期上下文记忆 | 时间过期（几分钟~几小时） |
| 用户显式声明的事实 | 高重要性 + 冲突驱动更新 |
| LLM 推理得出的假设 | 低置信度 + 快速衰减 |
| 敏感/隐私信息 | 强制时间过期 + 用户可控删除 |
| 高频访问记忆 | 保留 + 提升重要性 |

## 记忆类型定义

### 短期上下文记忆 (ShortTermContext)
- 用途：临时的上下文信息，如对话历史、临时笔记等
- 特征：短期有效，快速过期
- 默认过期时间：2小时

### 用户显式声明的事实 (ExplicitFact) 
- 用途：用户明确输入的重要事实信息
- 特征：高重要性，高置信度
- 处理方式：冲突检测和更新

### LLM推理得出的假设 (LLMInference)
- 用途：AI模型推理生成的假设和推论
- 特征：中等置信度，需要验证
- 处理方式：快速衰减，低置信度过滤

### 敏感/隐私信息 (SensitiveInfo)
- 用途：包含个人隐私或敏感数据的记忆
- 特征：需要安全处理，强制过期
- 处理方式：强制时间限制 + 用户可控删除

### 高频访问记忆 (FrequentAccess)
- 用途：经常被访问的重要记忆
- 特征：高访问频率，高重要性
- 处理方式：保留并提升重要性

## 遗忘策略

### 1. 时间过期策略 (TimeExpiration)
- 适用：短期上下文记忆
- 参数：过期时间（小时）
- 命令：`memself memory forget --strategy time-expiration --hours 2`

### 2. 低置信度遗忘策略 (LowConfidence)
- 适用：LLM推理得出的假设
- 参数：最小置信度阈值、最大存活时间
- 命令：`memself memory forget --strategy low-confidence --min-confidence 0.5 --hours 1`

### 3. 敏感数据遗忘策略 (SensitiveData)
- 适用：敏感/隐私信息
- 参数：最大存活时间
- 命令：`memself memory forget --strategy sensitive-data --days 7`

### 4. 显式事实冲突策略 (ExplicitFactConflict)
- 适用：用户显式声明的事实
- 参数：最大存活时间
- 命令：`memself memory forget --strategy explicit-fact-conflict --days 30`

### 5. 高频访问保持策略 (HighFrequency)
- 适用：高频访问记忆
- 参数：最小访问次数阈值
- 命令：`memself memory forget --strategy high-frequency --count 10`

### 6. 通用基于年龄遗忘策略 (AgeBased)
- 适用：所有类型记忆的通用过期
- 参数：最大存活时间
- 命令：`memself memory forget --strategy age-based --days 365`