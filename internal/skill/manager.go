package skill

import (
	"context"
	"fmt"
	"strings"

	"github.com/hohice/memself/internal/storage/filestore"
	"github.com/hohice/memself/pkg/ollama"
)

// Manager 技能管理器
type Manager struct {
	client     *ollama.Adapter
	skillStore *filestore.SkillStore
}

// NewManager 创建新的技能管理器
func NewManager(client *ollama.Adapter, skillStore *filestore.SkillStore) *Manager {
	return &Manager{
		client:     client,
		skillStore: skillStore,
	}
}

// MatchSkill 匹配最适合处理用户查询的技能
func (sm *Manager) MatchSkill(userQuery string) (*filestore.Skill, bool) {
	// 加载所有技能
	skills, err := sm.skillStore.LoadAllSkills()
	if err != nil {
		return nil, false
	}

	// 简单的关键词匹配策略
	for _, skill := range skills {
		for _, keyword := range skill.Trigger.IntentKeywords {
			if strings.Contains(strings.ToLower(userQuery), strings.ToLower(keyword)) {
				return skill, true
			}
		}
	}

	// 如果没有精确匹配，返回nil
	return nil, false
}

// ExecuteSkill 执行指定的技能
func (sm *Manager) ExecuteSkill(skill *filestore.Skill, input map[string]interface{}) (interface{}, error) {
	switch skill.Implementation.Type {
	case "llm_prompt":
		return sm.executeLLMPrompt(skill, input)
	case "shell", "wasm":
		return nil, fmt.Errorf("execution type %s not implemented yet", skill.Implementation.Type)
	default:
		return nil, fmt.Errorf("unknown execution type: %s", skill.Implementation.Type)
	}
}

// executeLLMPrompt 执行基于LLM提示的技能
func (sm *Manager) executeLLMPrompt(skill *filestore.Skill, input map[string]interface{}) (interface{}, error) {
	// 构建提示模板
	template := skill.Implementation.PromptTemplate

	// 替换输入变量
	for key, value := range input {
		placeholder := fmt.Sprintf("{{%s}}", key)
		template = strings.ReplaceAll(template, placeholder, fmt.Sprintf("%v", value))
	}

	// 使用AI客户端生成响应
	ctx := context.Background()
	response, err := sm.client.Generate(ctx, template, skill.Implementation.Model)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// SynthesizeResponse 根据记忆合成响应
func (sm *Manager) SynthesizeResponse(query string, relevantMemories []*filestore.MemoryItem) (string, error) {
	if len(relevantMemories) == 0 {
		return "我没有找到相关的信息来回答您的问题。", nil
	}

	// 构建上下文
	contextStr := "基于以下信息：\n"
	for i, memory := range relevantMemories {
		contextStr += fmt.Sprintf("%d. %s\n", i+1, memory.Content)
	}
	contextStr += fmt.Sprintf("\n问题：%s\n请根据以上信息给出回答：", query)

	ctx := context.Background()
	response, err := sm.client.Generate(ctx, contextStr, "")
	if err != nil {
		return "", err
	}

	return response, nil
}
