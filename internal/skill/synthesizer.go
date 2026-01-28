package skill

import (
	"fmt"

	"github.com/hohice/memself/internal/storage/filestore"
)

// SkillProposal 技能提案
type SkillProposal struct {
	Name           string                 `json:"name"`
	Description    string                 `json:"description"`
	DomainPath     []string               `json:"domain_path"`
	Trigger        filestore.SkillTrigger `json:"trigger"`
	Implementation filestore.SkillImpl    `json:"implementation"`
	Confidence     float64                `json:"confidence"` // 0.0-1.0
}

// Synthesizer 技能合成器
type Synthesizer struct {
	skillStore  *filestore.SkillStore
	memoryStore *filestore.MemoryStore
}

// NewSynthesizer 创建新的技能合成器
func NewSynthesizer(skillStore *filestore.SkillStore, memoryStore *filestore.MemoryStore) *Synthesizer {
	return &Synthesizer{
		skillStore:  skillStore,
		memoryStore: memoryStore,
	}
}

// CheckPatternAndProposeSkill 检查模式并提出新技能
func (syn *Synthesizer) CheckPatternAndProposeSkill(memories []*filestore.MemoryItem) (*SkillProposal, error) {
	// 简单的模式检测：查找频繁出现的主题或关键词
	if len(memories) < 3 {
		// 如果记忆数量太少，无法识别模式
		return nil, nil
	}

	// 统计关键词频率（简化版）
	keywordCount := make(map[string]int)
	for _, memory := range memories {
		// 提取简单的关键词（实际实现会更复杂）
		words := extractKeywords(memory.Content)
		for _, word := range words {
			keywordCount[word]++
		}
	}

	// 寻找高频关键词
	var topKeywords []string
	var maxCount int
	for keyword, count := range keywordCount {
		if count > maxCount && count >= 2 { // 至少出现两次才认为是模式
			maxCount = count
			topKeywords = append([]string{}, keyword)
		} else if count == maxCount && count >= 2 {
			topKeywords = append(topKeywords, keyword)
		}
	}

	if len(topKeywords) == 0 {
		// 没有发现明显的模式
		return nil, nil
	}

	// 生成技能提案
	proposal := &SkillProposal{
		Name:        fmt.Sprintf("Handle%sRequests", capitalizeFirst(topKeywords[0])),
		Description: fmt.Sprintf("Automatically handle requests related to %s based on learned patterns", topKeywords[0]),
		DomainPath:  []string{"automated", "patterns"},
		Trigger: filestore.SkillTrigger{
			IntentKeywords: topKeywords[:min(len(topKeywords), 3)], // 最多3个关键词
		},
		Implementation: filestore.SkillImpl{
			Type:           "llm_prompt",
			Model:          "llama3.2", // 默认模型
			PromptTemplate: generatePromptTemplate(topKeywords[0]),
		},
		Confidence: float64(maxCount) / float64(len(memories)), // 简单的置信度计算
	}

	return proposal, nil
}

// extractKeywords 提取关键词（简化版）
func extractKeywords(content string) []string {
	// 这里是一个简化的关键词提取方法
	// 实际实现会使用NLP技术
	words := []string{}

	// 简单的分词（按空格和标点符号分割）
	// 实际实现会更复杂，考虑语言特性和语义
	contentLower := ""
	for _, r := range content {
		if r >= 'A' && r <= 'Z' {
			contentLower += string(r - 'A' + 'a')
		} else {
			contentLower += string(r)
		}
	}

	// 简单按空格分割
	start := 0
	for i, r := range contentLower {
		if r == ' ' || r == ',' || r == '.' || r == '!' || r == '?' || r == ';' || r == ':' {
			if i > start {
				word := contentLower[start:i]
				if len(word) > 3 { // 忽略短词
					words = append(words, word)
				}
			}
			start = i + 1
		}
	}
	if start < len(contentLower) {
		word := contentLower[start:]
		if len(word) > 3 {
			words = append(words, word)
		}
	}

	return words
}

// capitalizeFirst 首字母大写
func capitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}

	result := ""
	for i, r := range s {
		if i == 0 {
			if r >= 'a' && r <= 'z' {
				result += string(r - 'a' + 'A')
			} else {
				result += string(r)
			}
		} else {
			result += string(r)
		}
		break // 处理首字符后就跳出循环
	}

	// 添加剩余字符
	for i, r := range s {
		if i > 0 {
			result += string(r)
		}
	}

	return result
}

// min 返回两个数中的较小值
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// generatePromptTemplate 生成提示模板
func generatePromptTemplate(topic string) string {
	return fmt.Sprintf(`针对关于%s的问题，请参考以下信息提供帮助：
{{context}}

用户问题：{{query}}
请提供详细且有用的回复。`, topic)
}
