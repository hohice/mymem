package ingestion

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/hohice/memself/internal/app"
	"github.com/hohice/memself/internal/storage/filestore"
	"github.com/hohice/memself/pkg/ai"
	"github.com/hohice/memself/pkg/utils"
)

// Ingester 文件导入器
type Ingester struct {
	appInstance *app.App
	aiClient    ai.Client
	memoryStore *filestore.MemoryStore
}

// NewIngester 创建新的导入器
func NewIngester(appInstance *app.App) *Ingester {
	return &Ingester{
		appInstance: appInstance,
		aiClient:    appInstance.GetAIClient(),
		memoryStore: appInstance.GetMemoryStore(),
	}
}

// IngestFromDirectory 从指定目录导入文件
func (i *Ingester) IngestFromDirectory(ctx context.Context, dirPath string, recursive bool) error {
	fmt.Printf("开始从目录 %s 导入文件...\n", dirPath)

	// 检查目录是否存在
	info, err := os.Stat(dirPath)
	if err != nil {
		return fmt.Errorf("无法访问目录 %s: %w", dirPath, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s 不是一个目录", dirPath)
	}

	// 遍历目录
	err = i.walkDirectory(ctx, dirPath, recursive)
	if err != nil {
		return fmt.Errorf("遍历目录时发生错误: %w", err)
	}

	fmt.Printf("目录 %s 的文件导入完成\n", dirPath)
	return nil
}

// walkDirectory 遍历目录并处理文件
func (i *Ingester) walkDirectory(ctx context.Context, dirPath string, recursive bool) error {
	var err error
	if recursive {
		err = filepath.WalkDir(dirPath, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			// 跳过目录
			if d.IsDir() {
				return nil
			}

			// 检查文件扩展名
			if i.isSupportedFile(path) {
				err := i.processFile(ctx, path)
				if err != nil {
					fmt.Printf("处理文件 %s 时发生错误: %v\n", path, err)
					// 继续处理其他文件
					return nil
				}
			}

			return nil
		})
	} else {
		entries, err := os.ReadDir(dirPath)
		if err != nil {
			return err
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			path := filepath.Join(dirPath, entry.Name())
			if i.isSupportedFile(path) {
				err := i.processFile(ctx, path)
				if err != nil {
					fmt.Printf("处理文件 %s 时发生错误: %v\n", path, err)
					// 继续处理其他文件
					continue
				}
			}
		}
	}

	return err
}

// isSupportedFile 检查文件是否为支持的格式
func (i *Ingester) isSupportedFile(filePath string) bool {
	return utils.IsSupportedFileType(filePath, []string{"md", "markdown", "pdf"})
}

// processFile 处理单个文件
func (i *Ingester) processFile(ctx context.Context, filePath string) error {
	var content string
	var err error

	ext := strings.ToLower(utils.GetFileExtension(filePath))
	switch ext {
	case "md", "markdown":
		content, err = i.readFileContent(filePath)
		if err != nil {
			return fmt.Errorf("读取 Markdown 文件失败: %w", err)
		}
	case "pdf":
		content, err = i.extractPDFContent(filePath)
		if err != nil {
			return fmt.Errorf("提取 PDF 文件内容失败: %w", err)
		}
	default:
		return fmt.Errorf("不支持的文件格式: %s", ext)
	}

	if content == "" {
		fmt.Printf("警告: 文件 %s 为空，跳过\n", filePath)
		return nil
	}

	// 获取相对于起始目录的路径作为知识路径
	// 首先获取绝对路径
	absFilePath, err := filepath.Abs(filePath)
	if err != nil {
		return fmt.Errorf("获取绝对路径失败: %w", err)
	}

	// 计算相对于当前目录的路径
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("获取当前工作目录失败: %w", err)
	}

	relPath, err := filepath.Rel(wd, absFilePath)
	if err != nil {
		// 如果无法计算相对路径，使用文件的目录结构
		relPath = absFilePath
	}

	// 分割路径为层级
	pathParts := strings.Split(filepath.Dir(relPath), string(filepath.Separator))

	// 移除开头的"."（如果存在）
	if len(pathParts) > 0 && pathParts[0] == "." {
		pathParts = pathParts[1:]
	}

	// 添加文件名作为最后一级路径
	filename := utils.GetFileNameWithoutExt(filePath)
	pathParts = append(pathParts, filename)

	fmt.Printf("正在导入文件: %s\n", filePath)

	// 使用应用实例的Ingest方法添加记忆
	err = i.appInstance.Ingest(ctx, content, filePath, pathParts, []string{"imported", ext})
	if err != nil {
		return fmt.Errorf("导入文件内容失败: %w", err)
	}

	fmt.Printf("成功导入文件: %s\n", filePath)
	return nil
}

// readFileContent 读取文本文件内容（如 Markdown）
func (i *Ingester) readFileContent(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// extractPDFContent 提取 PDF 文件内容
func (i *Ingester) extractPDFContent(filePath string) (string, error) {
	// 这里需要一个 PDF 提取库，目前我们返回一个占位符
	// 在实际实现中，需要导入如 "github.com/pdfcpu/pdfcpu/pkg/api" 这样的库
	return fmt.Sprintf("PDF内容提取功能待实现: %s", utils.GetFileNameWithoutExt(filePath)), nil
}

// IngestFromFile 导入单个文件
func (i *Ingester) IngestFromFile(ctx context.Context, filePath string) error {
	if !i.isSupportedFile(filePath) {
		return fmt.Errorf("不支持的文件格式: %s", utils.GetFileExtension(filePath))
	}

	return i.processFile(ctx, filePath)
}
