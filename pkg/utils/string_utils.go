package utils

import (
	"strings"
)

// ParseTags 解析标签字符串，按逗号分割
func ParseTags(tagsStr string) []string {
	// 按逗号分割标签
	if tagsStr == "" {
		return []string{}
	}
	
	// 简单按逗号分割
	tags := []string{}
	current := ""
	for _, char := range tagsStr {
		if char == ',' {
			// 去除前后空格
			tag := TrimSpace(current)
			if tag != "" {
				tags = append(tags, tag)
			}
			current = ""
		} else {
			current += string(char)
		}
	}
	// 添加最后一个标签
	tag := TrimSpace(current)
	if tag != "" {
		tags = append(tags, tag)
	}
	return tags
}

// TrimSpace 简单的去除前后空格函数
func TrimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && s[start] == ' ' {
		start++
	}
	for start < end && s[end-1] == ' ' {
		end--
	}
	return s[start:end]
}

// ContainsAny 检查字符串是否包含任何给定的子串
func ContainsAny(s string, substrs []string) bool {
	for _, substr := range substrs {
		if strings.Contains(s, substr) {
			return true
		}
	}
	return false
}

// NormalizePath 标准化路径格式
func NormalizePath(path string) string {
	return strings.ReplaceAll(path, "\\", "/")
}

// IsEmpty 检查字符串是否为空或只包含空白字符
func IsEmpty(s string) bool {
	return strings.TrimSpace(s) == ""
}