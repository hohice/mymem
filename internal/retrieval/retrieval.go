package retrieval

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/hohice/memself/pkg/ai"
)

// Template 表示提示词模板
type Template struct {
	ID          string    `json:"id"`
	Intent      string    `json:"intent"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Author      string    `json:"author"`
	CreatedAt   time.Time `json:"created_at"`
}

// TemplateVersion 表示模板的版本
type TemplateVersion struct {
	ID         string    `json:"id"`
	TemplateID string    `json:"template_id"`
	Version    string    `json:"version"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
}

// ABTest 表示A/B测试配置
type ABTest struct {
	Intent    string    `json:"intent"`
	Active    bool      `json:"active"`
	Strategy  string    `json:"strategy"`
	CreatedAt time.Time `json:"created_at"`
}

// ABTestVersion 表示A/B测试中的版本配置
type ABTestVersion struct {
	Intent    string  `json:"intent"`
	VersionID string  `json:"version_id"`
	Weight    float64 `json:"weight"`
}

// EvaluationLog 表示评估日志
type EvaluationLog struct {
	ID         string      `json:"id"`
	VersionID  string      `json:"version_id"`
	Response   string      `json:"response"`
	Metrics    interface{} `json:"metrics_json"` // JSON格式的指标数据
	HumanScore *float64    `json:"human_score,omitempty"`
	Timestamp  time.Time   `json:"timestamp"`
}

// Suggestion 表示AI建议
type Suggestion struct {
	ID              string    `json:"id"`
	OriginalPrompt  string    `json:"original_prompt"`
	UsageContext    string    `json:"usage_context"`
	Analysis        string    `json:"analysis"`         // 问题分析
	Suggestions     []string  `json:"suggestions"`      // 具体改进建议列表
	OptimizedPrompt string    `json:"optimized_prompt"` // 改写后的完整提示词
	CreatedAt       time.Time `json:"created_at"`
}

// SuggestionVote 表示对建议的投票
type SuggestionVote struct {
	SuggestionID string    `json:"suggestion_id"`
	UserID       string    `json:"user_id"`
	Score        int       `json:"score"` // 1-5星
	Comment      string    `json:"comment"`
	Timestamp    time.Time `json:"timestamp"`
}

// GenericFileStore 通用文件存储
type GenericFileStore struct {
	storeDir string
	mutex    sync.RWMutex
}

// NewGenericFileStore 创建新的通用文件存储
func NewGenericFileStore(storeDir string) *GenericFileStore {
	return &GenericFileStore{
		storeDir: storeDir,
	}
}

// SaveData 保存数据到文件
func (gfs *GenericFileStore) SaveData(filename string, data interface{}) error {
	gfs.mutex.Lock()
	defer gfs.mutex.Unlock()

	// 确保目录存在
	if err := os.MkdirAll(gfs.storeDir, 0755); err != nil {
		return err
	}

	// 序列化数据
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	// 使用原子写入：先写入临时文件，然后重命名
	tempFile := filepath.Join(gfs.storeDir, filename+".tmp")

	err = os.WriteFile(tempFile, jsonData, 0644)
	if err != nil {
		return err
	}

	// 重命名临时文件为正式文件（原子操作）
	finalPath := filepath.Join(gfs.storeDir, filename)
	err = os.Rename(tempFile, finalPath)
	if err != nil {
		// 尝试清理临时文件
		os.Remove(tempFile)
		return err
	}

	return nil
}

// LoadData 从文件加载数据
func (gfs *GenericFileStore) LoadData(filename string, data interface{}) error {
	gfs.mutex.RLock()
	defer gfs.mutex.RUnlock()

	filePath := filepath.Join(gfs.storeDir, filename)
	jsonData, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	err = json.Unmarshal(jsonData, data)
	if err != nil {
		return err
	}

	return nil
}

// ListFiles 列出目录中的所有文件
func (gfs *GenericFileStore) ListFiles() ([]string, error) {
	gfs.mutex.RLock()
	defer gfs.mutex.RUnlock()

	files, err := os.ReadDir(gfs.storeDir)
	if err != nil {
		return nil, err
	}

	var filenames []string
	for _, file := range files {
		if !file.IsDir() && filepath.Ext(file.Name()) == ".json" {
			filenames = append(filenames, file.Name())
		}
	}

	return filenames, nil
}

// SmartPromptRewriter 智能提示词改写器
type SmartPromptRewriter struct {
	suggestionStore *GenericFileStore // 建议存储
	voteStore       *GenericFileStore // 投票存储
	aiClient        ai.Client         // AI客户端
}

// NewSmartPromptRewriter 创建新的智能提示词改写器
func NewSmartPromptRewriter(dataRootDir string, aiClient ai.Client) *SmartPromptRewriter {
	suggestionDir := filepath.Join(dataRootDir, "suggestions")
	voteDir := filepath.Join(dataRootDir, "suggestion_votes")

	return &SmartPromptRewriter{
		suggestionStore: NewGenericFileStore(suggestionDir),
		voteStore:       NewGenericFileStore(voteDir),
		aiClient:        aiClient,
	}
}

// AnalyzeAndSuggest 分析原始提示词，输出问题诊断与改写建议
func (spr *SmartPromptRewriter) AnalyzeAndSuggest(ctx context.Context, originalPrompt, usageContext string, performanceData map[string]interface{}) (string, error) {
	suggestionID := fmt.Sprintf("sug_%d", time.Now().UnixNano())

	// 使用AI生成分析和建议
	analysis, suggestions, optimizedPrompt, err := spr.generateSuggestions(ctx, originalPrompt, usageContext, performanceData)
	if err != nil {
		return "", fmt.Errorf("generate suggestions error: %w", err)
	}

	suggestion := &Suggestion{
		ID:              suggestionID,
		OriginalPrompt:  originalPrompt,
		UsageContext:    usageContext,
		Analysis:        analysis,
		Suggestions:     suggestions,
		OptimizedPrompt: optimizedPrompt,
		CreatedAt:       time.Now(),
	}

	// 保存建议
	filename := fmt.Sprintf("%s.json", suggestionID)
	err = spr.suggestionStore.SaveData(filename, suggestion)
	if err != nil {
		return "", fmt.Errorf("save suggestion error: %w", err)
	}

	return suggestionID, nil
}

// generateSuggestions 使用AI生成建议
func (spr *SmartPromptRewriter) generateSuggestions(ctx context.Context, originalPrompt, usageContext string, performanceData map[string]interface{}) (string, []string, string, error) {
	// 构建提示词来分析原始提示词
	prompt := fmt.Sprintf(`你是一个专业的提示词工程师。请分析以下提示词的问题并提供改进建议：

原始提示词：
%s

使用场景：%s

请提供：
1. 问题分析（指出原始提示词存在的问题）
2. 具体改进建议列表（提供3-5个具体可操作的建议）
3. 改写后的完整提示词（优化后的版本）

请严格按照以下JSON格式输出：
{
  "analysis": "问题分析",
  "suggestions": ["建议1", "建议2", "建议3"],
  "optimized_prompt": "优化后的提示词"
}`, originalPrompt, usageContext)

	// 调用AI生成分析和建议
	model := "llama3.2" // 使用默认模型
	response, err := spr.aiClient.Generate(ctx, prompt, model)
	if err != nil {
		return "", nil, "", fmt.Errorf("AI generation error: %w", err)
	}

	// 解析AI的响应
	var result struct {
		Analysis        string   `json:"analysis"`
		Suggestions     []string `json:"suggestions"`
		OptimizedPrompt string   `json:"optimized_prompt"`
	}

	// 尝试解析JSON响应
	if err := json.Unmarshal([]byte(response), &result); err != nil {
		// 如果JSON解析失败，尝试提取关键部分
		result.Analysis = "AI分析结果"
		result.Suggestions = []string{"AI生成的建议"}
		result.OptimizedPrompt = response
	}

	return result.Analysis, result.Suggestions, result.OptimizedPrompt, nil
}

// VoteOnSuggestion 允许用户对AI建议进行打分和评论
func (spr *SmartPromptRewriter) VoteOnSuggestion(ctx context.Context, suggestionID, userID string, score int, comment string) (bool, error) {
	if score < 1 || score > 5 {
		return false, fmt.Errorf("score must be between 1 and 5")
	}

	vote := &SuggestionVote{
		SuggestionID: suggestionID,
		UserID:       userID,
		Score:        score,
		Comment:      comment,
		Timestamp:    time.Now(),
	}

	voteID := fmt.Sprintf("%s_%s", suggestionID, userID)
	filename := fmt.Sprintf("%s.json", voteID)
	err := spr.voteStore.SaveData(filename, vote)
	if err != nil {
		return false, fmt.Errorf("save vote error: %w", err)
	}

	return true, nil
}

// GetSuggestionFeedback 获取某条建议的聚合投票统计与评论
func (spr *SmartPromptRewriter) GetSuggestionFeedback(ctx context.Context, suggestionID string) (float64, int, []map[string]interface{}, error) {
	files, err := spr.voteStore.ListFiles()
	if err != nil {
		return 0, 0, nil, fmt.Errorf("list votes error: %w", err)
	}

	var totalScore float64
	var voteCount int
	var comments []map[string]interface{}

	for _, filename := range files {
		if filepath.HasPrefix(filename, suggestionID+"_") && filepath.Ext(filename) == ".json" {
			var vote SuggestionVote
			err := spr.voteStore.LoadData(filename, &vote)
			if err != nil {
				continue
			}

			if vote.SuggestionID == suggestionID {
				totalScore += float64(vote.Score)
				voteCount++

				comment := map[string]interface{}{
					"user_id":   vote.UserID,
					"score":     vote.Score,
					"comment":   vote.Comment,
					"timestamp": vote.Timestamp,
				}
				comments = append(comments, comment)
			}
		}
	}

	var avgScore float64
	if voteCount > 0 {
		avgScore = totalScore / float64(voteCount)
	}

	return avgScore, voteCount, comments, nil
}

// ShouldAdoptSuggestion 基于投票数据判断是否应采纳该建议
func (spr *SmartPromptRewriter) ShouldAdoptSuggestion(ctx context.Context, suggestionID string) (bool, error) {
	avgScore, totalVotes, _, err := spr.GetSuggestionFeedback(ctx, suggestionID)
	if err != nil {
		return false, fmt.Errorf("get suggestion feedback error: %w", err)
	}

	// 根据规则判断是否采纳建议
	if totalVotes >= 3 && avgScore >= 4.0 {
		return true, nil
	}

	return false, nil
}

// GetSuggestion 获取建议详情
func (spr *SmartPromptRewriter) GetSuggestion(ctx context.Context, suggestionID string) (*Suggestion, error) {
	filename := fmt.Sprintf("%s.json", suggestionID)
	var suggestion Suggestion
	err := spr.suggestionStore.LoadData(filename, &suggestion)
	if err != nil {
		return nil, fmt.Errorf("load suggestion error: %w", err)
	}

	return &suggestion, nil
}

// ContextEngineeringManager 上下文工程管理器
type ContextEngineeringManager struct {
	templateStore      *GenericFileStore    // 模板存储
	versionStore       *GenericFileStore    // 版本存储
	abTestStore        *GenericFileStore    // A/B测试配置存储
	abTestVersionStore *GenericFileStore    // A/B测试版本存储
	evaluationStore    *GenericFileStore    // 评估日志存储
	smartRewriter      *SmartPromptRewriter // 智能提示词改写器
	mutex              sync.RWMutex         // 用于并发安全
}

// NewContextEngineeringManager 创建新的上下文工程管理器
func NewContextEngineeringManager(dataRootDir string, aiClient ai.Client) *ContextEngineeringManager {
	// 使用项目的文件存储目录
	templateDir := filepath.Join(dataRootDir, "prompt_templates")
	versionDir := filepath.Join(dataRootDir, "prompt_versions")
	abTestDir := filepath.Join(dataRootDir, "ab_tests")
	abTestVersionDir := filepath.Join(dataRootDir, "ab_test_versions")
	evaluationDir := filepath.Join(dataRootDir, "evaluation_logs")

	return &ContextEngineeringManager{
		templateStore:      NewGenericFileStore(templateDir),
		versionStore:       NewGenericFileStore(versionDir),
		abTestStore:        NewGenericFileStore(abTestDir),
		abTestVersionStore: NewGenericFileStore(abTestVersionDir),
		evaluationStore:    NewGenericFileStore(evaluationDir),
		smartRewriter:      NewSmartPromptRewriter(dataRootDir, aiClient),
	}
}

// GetSmartPromptRewriter 获取智能提示词改写器
func (cem *ContextEngineeringManager) GetSmartPromptRewriter() *SmartPromptRewriter {
	return cem.smartRewriter
}

// CreateTemplate 创建提示词模板
func (cem *ContextEngineeringManager) CreateTemplate(ctx context.Context, intent, name, content, author, description string) (string, string, error) {
	cem.mutex.Lock()
	defer cem.mutex.Unlock()

	// 生成模板ID
	templateID := fmt.Sprintf("tmpl_%d", time.Now().UnixNano())

	// 创建模板
	template := &Template{
		ID:          templateID,
		Intent:      intent,
		Name:        name,
		Description: description,
		Author:      author,
		CreatedAt:   time.Now(),
	}

	// 保存模板
	templateFilename := fmt.Sprintf("%s.json", templateID)
	err := cem.templateStore.SaveData(templateFilename, template)
	if err != nil {
		return "", "", fmt.Errorf("save template error: %w", err)
	}

	// 创建初始版本
	versionID := fmt.Sprintf("ver_%d", time.Now().UnixNano())
	version := &TemplateVersion{
		ID:         versionID,
		TemplateID: templateID,
		Version:    "1.0",
		Content:    content,
		CreatedAt:  time.Now(),
	}

	// 保存版本
	versionFilename := fmt.Sprintf("%s.json", versionID)
	err = cem.versionStore.SaveData(versionFilename, version)
	if err != nil {
		return "", "", fmt.Errorf("save version error: %w", err)
	}

	return templateID, versionID, nil
}

// GetTemplate 获取提示词模板
func (cem *ContextEngineeringManager) GetTemplate(ctx context.Context, templateID string) (*Template, error) {
	cem.mutex.RLock()
	defer cem.mutex.RUnlock()

	filename := fmt.Sprintf("%s.json", templateID)
	var template Template
	err := cem.templateStore.LoadData(filename, &template)
	if err != nil {
		return nil, fmt.Errorf("load template error: %w", err)
	}

	return &template, nil
}

// UpdateTemplateVersion 为模板添加新版本
func (cem *ContextEngineeringManager) UpdateTemplateVersion(ctx context.Context, templateID, newContent, version string) (string, error) {
	cem.mutex.Lock()
	defer cem.mutex.Unlock()

	// 生成版本ID
	versionID := fmt.Sprintf("ver_%d", time.Now().UnixNano())

	versionObj := &TemplateVersion{
		ID:         versionID,
		TemplateID: templateID,
		Version:    version,
		Content:    newContent,
		CreatedAt:  time.Now(),
	}

	// 保存版本
	versionFilename := fmt.Sprintf("%s.json", versionID)
	err := cem.versionStore.SaveData(versionFilename, versionObj)
	if err != nil {
		return "", fmt.Errorf("save version error: %w", err)
	}

	return versionID, nil
}

// GetTemplateVersion 获取模板的特定版本
func (cem *ContextEngineeringManager) GetTemplateVersion(ctx context.Context, versionID string) (*TemplateVersion, error) {
	cem.mutex.RLock()
	defer cem.mutex.RUnlock()

	filename := fmt.Sprintf("%s.json", versionID)
	var version TemplateVersion
	err := cem.versionStore.LoadData(filename, &version)
	if err != nil {
		return nil, fmt.Errorf("load version error: %w", err)
	}

	return &version, nil
}

// ConfigureABTest 配置A/B测试
func (cem *ContextEngineeringManager) ConfigureABTest(ctx context.Context, intent string, versions []map[string]interface{}, strategy string) (bool, error) {
	cem.mutex.Lock()
	defer cem.mutex.Unlock()

	// 保存A/B测试配置
	abTest := &ABTest{
		Intent:    intent,
		Active:    true,
		Strategy:  strategy,
		CreatedAt: time.Now(),
	}

	abTestFilename := fmt.Sprintf("abtest_%s.json", intent)
	err := cem.abTestStore.SaveData(abTestFilename, abTest)
	if err != nil {
		return false, fmt.Errorf("save AB test error: %w", err)
	}

	// 保存A/B测试版本配置
	for _, v := range versions {
		versionID, ok := v["version_id"].(string)
		if !ok {
			continue
		}

		weight, ok := v["weight"].(float64)
		if !ok {
			// 尝试转换为float64
			if f, ok := v["weight"].(float32); ok {
				weight = float64(f)
			} else if i, ok := v["weight"].(int); ok {
				weight = float64(i)
			} else {
				continue
			}
		}

		abTestVersion := &ABTestVersion{
			Intent:    intent,
			VersionID: versionID,
			Weight:    weight,
		}

		abTestVersionFilename := fmt.Sprintf("abtest_ver_%s_%s.json", intent, versionID)
		err = cem.abTestVersionStore.SaveData(abTestVersionFilename, abTestVersion)
		if err != nil {
			return false, fmt.Errorf("save AB test version error: %w", err)
		}
	}

	return true, nil
}

// GetActiveVersionForIntent 根据意图获取当前应该使用的版本
func (cem *ContextEngineeringManager) GetActiveVersionForIntent(ctx context.Context, intent string, userID *string) (string, string, *string, error) {
	cem.mutex.RLock()
	defer cem.mutex.RUnlock()

	// 检查A/B测试是否激活
	abTestFilename := fmt.Sprintf("abtest_%s.json", intent)
	var abTest ABTest
	err := cem.abTestStore.LoadData(abTestFilename, &abTest)
	if err != nil {
		// 如果没有A/B测试配置，返回最新版本
		return cem.getLatestVersionForIntent(intent)
	}

	if !abTest.Active {
		// 如果A/B测试未激活，返回最新版本
		return cem.getLatestVersionForIntent(intent)
	}

	// 获取A/B测试版本配置
	versions, err := cem.getABTestVersionsForIntent(intent)
	if err != nil {
		return "", "", nil, fmt.Errorf("get AB test versions error: %w", err)
	}

	if len(versions) == 0 {
		// 如果没有A/B测试版本，返回最新版本
		return cem.getLatestVersionForIntent(intent)
	}

	// 根据策略选择版本（这里简化为随机选择，基于权重）
	selectedVersion := cem.selectVersionByWeight(versions, userID)

	// 获取版本详情
	versionDetail, err := cem.GetTemplateVersion(ctx, selectedVersion.VersionID)
	if err != nil {
		return "", "", nil, fmt.Errorf("get version detail error: %w", err)
	}

	testGroup := "A" // 简化处理，实际可以根据userID和版本ID确定组别
	return versionDetail.ID, versionDetail.Content, &testGroup, nil
}

// getLatestVersionForIntent 获取意图的最新版本
func (cem *ContextEngineeringManager) getLatestVersionForIntent(intent string) (string, string, *string, error) {
	// 首先获取所有模板
	templates, err := cem.ListTemplates(context.Background())
	if err != nil {
		return "", "", nil, fmt.Errorf("list templates error: %w", err)
	}

	var targetTemplateID string
	for _, tmpl := range templates {
		if tmpl.Intent == intent {
			targetTemplateID = tmpl.ID
			break
		}
	}

	if targetTemplateID == "" {
		return "", "", nil, fmt.Errorf("no template found for intent: %s", intent)
	}

	// 获取该模板的所有版本
	versions, err := cem.getAllVersionsForTemplate(targetTemplateID)
	if err != nil {
		return "", "", nil, fmt.Errorf("get versions for template error: %w", err)
	}

	if len(versions) == 0 {
		return "", "", nil, fmt.Errorf("no versions found for template: %s", targetTemplateID)
	}

	// 找到最新的版本
	var latestVersion *TemplateVersion
	for _, version := range versions {
		if latestVersion == nil || version.CreatedAt.After(latestVersion.CreatedAt) {
			latestVersion = version
		}
	}

	if latestVersion == nil {
		return "", "", nil, fmt.Errorf("no latest version found for intent: %s", intent)
	}

	testGroup := "default"
	return latestVersion.ID, latestVersion.Content, &testGroup, nil
}

// getAllVersionsForTemplate 获取模板的所有版本
func (cem *ContextEngineeringManager) getAllVersionsForTemplate(templateID string) ([]*TemplateVersion, error) {
	files, err := cem.versionStore.ListFiles()
	if err != nil {
		return nil, fmt.Errorf("read version directory error: %w", err)
	}

	var versions []*TemplateVersion
	for _, filename := range files {
		var version TemplateVersion
		err := cem.versionStore.LoadData(filename, &version)
		if err != nil {
			continue
		}

		if version.TemplateID == templateID {
			versions = append(versions, &version)
		}
	}

	return versions, nil
}

// getABTestVersionsForIntent 获取A/B测试的版本配置
func (cem *ContextEngineeringManager) getABTestVersionsForIntent(intent string) ([]ABTestVersion, error) {
	files, err := cem.abTestVersionStore.ListFiles()
	if err != nil {
		return nil, err
	}

	var versions []ABTestVersion
	for _, filename := range files {
		// 检查文件名是否匹配intent
		if filepath.HasPrefix(filename, fmt.Sprintf("abtest_ver_%s_", intent)) {
			var version ABTestVersion
			err := cem.abTestVersionStore.LoadData(filename, &version)
			if err != nil {
				continue
			}

			versions = append(versions, version)
		}
	}

	return versions, nil
}

// selectVersionByWeight 根据权重选择版本
func (cem *ContextEngineeringManager) selectVersionByWeight(versions []ABTestVersion, userID *string) ABTestVersion {
	if len(versions) == 0 {
		return ABTestVersion{}
	}

	// 简化的权重选择逻辑
	totalWeight := 0.0
	for _, v := range versions {
		totalWeight += v.Weight
	}

	if totalWeight <= 0 {
		// 如果总权重无效，随机选择一个
		return versions[0]
	}

	// 这里简化处理，实际应该根据userID生成一个确定性的随机数
	// 为了演示目的，我们简单地选择第一个
	return versions[0]
}

// LogEvaluation 记录模板调用的评估结果
func (cem *ContextEngineeringManager) LogEvaluation(ctx context.Context, versionID, response string, metrics map[string]float64, humanScore *float64) (string, error) {
	cem.mutex.Lock()
	defer cem.mutex.Unlock()

	logID := fmt.Sprintf("eval_%d", time.Now().UnixNano())

	log := &EvaluationLog{
		ID:         logID,
		VersionID:  versionID,
		Response:   response,
		Metrics:    metrics,
		HumanScore: humanScore,
		Timestamp:  time.Now(),
	}

	logFilename := fmt.Sprintf("%s.json", logID)
	err := cem.evaluationStore.SaveData(logFilename, log)
	if err != nil {
		return "", fmt.Errorf("save evaluation log error: %w", err)
	}

	return logID, nil
}

// ListTemplates 列出所有模板
func (cem *ContextEngineeringManager) ListTemplates(ctx context.Context) ([]*Template, error) {
	cem.mutex.RLock()
	defer cem.mutex.RUnlock()

	files, err := cem.templateStore.ListFiles()
	if err != nil {
		return nil, fmt.Errorf("read template directory error: %w", err)
	}

	var templates []*Template
	for _, filename := range files {
		var template Template
		err := cem.templateStore.LoadData(filename, &template)
		if err != nil {
			continue
		}

		templates = append(templates, &template)
	}

	return templates, nil
}
