package skillformat

import (
	"encoding/json"
	"fmt"

	"github.com/hohice/memself/internal/storage/filestore"
)

// Formatter 技能格式转换器
type Formatter struct{}

// NewFormatter 创建新的格式转换器
func NewFormatter() *Formatter {
	return &Formatter{}
}

// ExportClaude 将技能导出为 Claude 格式
func (f *Formatter) ExportClaude(skill *filestore.Skill) (string, error) {
	claudeFormat := map[string]interface{}{
		"name":             skill.Name,
		"skill_id":         skill.SkillID,
		"description":      fmt.Sprintf("Skill: %s", skill.Name),
		"domain_path":      skill.DomainPath,
		"trigger_keywords": skill.Trigger.IntentKeywords,
		"implementation_type": skill.Implementation.Type,
		"model":            skill.Implementation.Model,
		"prompt_template":  skill.Implementation.PromptTemplate,
	}

	jsonBytes, err := json.MarshalIndent(claudeFormat, "", "  ")
	if err != nil {
		return "", err
	}

	return string(jsonBytes), nil
}

// ImportClaude 从 Claude 格式导入技能
func (f *Formatter) ImportClaude(content string) (*filestore.Skill, error) {
	var claudeData map[string]interface{}
	err := json.Unmarshal([]byte(content), &claudeData)
	if err != nil {
		return nil, fmt.Errorf("error parsing Claude format: %w", err)
	}

	skill := &filestore.Skill{
		SkillID:    getStringValue(claudeData, "skill_id", "imported_claude_skill"),
		Name:       getStringValue(claudeData, "name", "Imported Claude Skill"),
		DomainPath: getStringSliceValue(claudeData, "domain_path", []string{}),
		Trigger: filestore.SkillTrigger{
			IntentKeywords: getStringSliceValue(claudeData, "trigger_keywords", []string{"imported", "claude"}),
		},
		Implementation: filestore.SkillImpl{
			Type:           getStringValue(claudeData, "implementation_type", "function"),
			Model:          getStringValue(claudeData, "model", ""),
			PromptTemplate: getStringValue(claudeData, "prompt_template", content),
		},
	}

	return skill, nil
}

// ExportOpenCode 将技能导出为 OpenCode 格式
func (f *Formatter) ExportOpenCode(skill *filestore.Skill) (string, error) {
	opencodeFormat := map[string]interface{}{
		"skill_id":    skill.SkillID,
		"name":        skill.Name,
		"description": fmt.Sprintf("Skill: %s", skill.Name),
		"domain_path": skill.DomainPath,
		"trigger": map[string]interface{}{
			"keywords": skill.Trigger.IntentKeywords,
		},
		"implementation": map[string]interface{}{
			"type":            skill.Implementation.Type,
			"model":           skill.Implementation.Model,
			"prompt_template": skill.Implementation.PromptTemplate,
			"script_path":     skill.Implementation.ScriptPath,
		},
	}

	jsonBytes, err := json.MarshalIndent(opencodeFormat, "", "  ")
	if err != nil {
		return "", err
	}

	return string(jsonBytes), nil
}

// ImportOpenCode 从 OpenCode 格式导入技能
func (f *Formatter) ImportOpenCode(content string) (*filestore.Skill, error) {
	var opencodeData map[string]interface{}
	err := json.Unmarshal([]byte(content), &opencodeData)
	if err != nil {
		return nil, fmt.Errorf("error parsing OpenCode format: %w", err)
	}

	triggerData, ok := opencodeData["trigger"].(map[string]interface{})
	if !ok {
		triggerData = map[string]interface{}{}
	}

	implData, ok := opencodeData["implementation"].(map[string]interface{})
	if !ok {
		implData = map[string]interface{}{}
	}

	skill := &filestore.Skill{
		SkillID:    getStringValue(opencodeData, "skill_id", "imported_opencode_skill"),
		Name:       getStringValue(opencodeData, "name", "Imported OpenCode Skill"),
		DomainPath: getStringSliceValue(opencodeData, "domain_path", []string{}),
		Trigger: filestore.SkillTrigger{
			IntentKeywords: getStringSliceValue(triggerData, "keywords", []string{"imported", "opencode"}),
		},
		Implementation: filestore.SkillImpl{
			Type:           getStringValue(implData, "type", "function"),
			Model:          getStringValue(implData, "model", ""),
			PromptTemplate: getStringValue(implData, "prompt_template", content),
			ScriptPath:     getStringValue(implData, "script_path", ""),
		},
	}

	return skill, nil
}

// ExportMemSelf 将技能导出为 MemSelf 本地格式
func (f *Formatter) ExportMemSelf(skill *filestore.Skill) (string, error) {
	jsonBytes, err := json.MarshalIndent(skill, "", "  ")
	if err != nil {
		return "", err
	}

	return string(jsonBytes), nil
}

// ImportMemSelf 从 MemSelf 本地格式导入技能
func (f *Formatter) ImportMemSelf(content string) (*filestore.Skill, error) {
	var skill filestore.Skill
	err := json.Unmarshal([]byte(content), &skill)
	if err != nil {
		return nil, fmt.Errorf("error parsing MemSelf format: %w", err)
	}

	return &skill, nil
}

// getStringValue 从 map 中获取字符串值，如果不存在则返回默认值
func getStringValue(data map[string]interface{}, key, defaultValue string) string {
	if val, ok := data[key].(string); ok {
		return val
	}
	return defaultValue
}

// getStringSliceValue 从 map 中获取字符串切片值，如果不存在则返回默认值
func getStringSliceValue(data map[string]interface{}, key string, defaultValue []string) []string {
	if val, ok := data[key].([]interface{}); ok {
		result := make([]string, len(val))
		for i, v := range val {
			if str, ok := v.(string); ok {
				result[i] = str
			} else {
				result[i] = fmt.Sprintf("%v", v)
			}
		}
		return result
	}
	return defaultValue
}