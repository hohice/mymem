package filestore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Skill 技能结构
type Skill struct {
	SkillID        string       `json:"skill_id"`
	Name           string       `json:"name"`
	DomainPath     []string     `json:"domain_path"`
	Trigger        SkillTrigger `json:"trigger"`
	Implementation SkillImpl    `json:"implementation"`
}

// SkillTrigger 技能触发器
type SkillTrigger struct {
	IntentKeywords []string `json:"intent_keywords"`
}

// SkillImpl 技能实现
type SkillImpl struct {
	Type           string `json:"type"`            // "llm_prompt", "shell", "wasm"
	Model          string `json:"model,omitempty"` // for llm_prompt
	PromptTemplate string `json:"prompt_template,omitempty"`
	ScriptPath     string `json:"script_path,omitempty"` // for shell/wasm
}

// SkillStore 技能存储结构
type SkillStore struct {
	skillsDir string
	mutex     sync.RWMutex
}

// NewSkillStore 创建新的技能存储
func NewSkillStore(skillsDir string) *SkillStore {
	return &SkillStore{
		skillsDir: skillsDir,
	}
}

// LoadAllSkills 加载所有技能
func (ss *SkillStore) LoadAllSkills() ([]*Skill, error) {
	ss.mutex.RLock()
	defer ss.mutex.RUnlock()

	var skills []*Skill

	files, err := os.ReadDir(ss.skillsDir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".yaml") || strings.HasSuffix(file.Name(), ".json") {
			filePath := filepath.Join(ss.skillsDir, file.Name())
			data, err := os.ReadFile(filePath)
			if err != nil {
				continue // 跳过无法读取的文件
			}

			var skill Skill
			// 尝试解析JSON
			err = json.Unmarshal(data, &skill)
			if err != nil {
				continue // 跳过无法解析的文件
			}

			skills = append(skills, &skill)
		}
	}

	return skills, nil
}

// LoadSkill 加载指定ID的技能
func (ss *SkillStore) LoadSkill(id string) (*Skill, error) {
	return ss.GetSkillByID(id)
}

// SaveSkill 保存技能到文件
func (ss *SkillStore) SaveSkill(skill *Skill) error {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	// 确保目录存在
	if err := os.MkdirAll(ss.skillsDir, 0755); err != nil {
		return err
	}

	// 生成文件名
	filename := fmt.Sprintf("%s.json", skill.SkillID)
	if skill.SkillID == "" {
		// 如果没有提供ID，则生成一个
		timestamp := fmt.Sprintf("%d", int64(len(skill.Name)+len(skill.DomainPath)*1000))
		filename = fmt.Sprintf("skill_%s_%s.json", skill.Name, timestamp)
	}

	// 将技能序列化为JSON
	data, err := json.MarshalIndent(skill, "", "  ")
	if err != nil {
		return err
	}

	// 使用原子写入：先写入临时文件，然后重命名
	tempFile := filepath.Join(ss.skillsDir, filename+".tmp")
	err = os.WriteFile(tempFile, data, 0644)
	if err != nil {
		return err
	}

	// 重命名临时文件为正式文件（原子操作）
	finalPath := filepath.Join(ss.skillsDir, filename)
	err = os.Rename(tempFile, finalPath)
	if err != nil {
		// 尝试清理临时文件
		os.Remove(tempFile)
		return err
	}

	return nil
}

// GetSkillByID 根据ID获取技能
func (ss *SkillStore) GetSkillByID(id string) (*Skill, error) {
	ss.mutex.RLock()
	defer ss.mutex.RUnlock()

	// 查找匹配ID的技能文件
	files, err := os.ReadDir(ss.skillsDir)
	if err != nil {
		return nil, err
	}

	filename := fmt.Sprintf("%s.json", id)
	for _, file := range files {
		if file.Name() == filename {
			filePath := filepath.Join(ss.skillsDir, file.Name())
			data, err := os.ReadFile(filePath)
			if err != nil {
				return nil, err
			}

			var skill Skill
			err = json.Unmarshal(data, &skill)
			if err != nil {
				return nil, err
			}

			return &skill, nil
		}
	}

	return nil, fmt.Errorf("skill with ID %s not found", id)
}