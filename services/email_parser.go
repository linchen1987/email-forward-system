package services

import (
	"strings"
	"regexp"
)

// EmailParser 邮件解析器
type EmailParser struct{}

// ParseResult 解析结果
type ParseResult struct {
	Keyword    string `json:"keyword"`
	TargetName string `json:"target_name"`
	IsValid    bool   `json:"is_valid"`
}

// NewEmailParser 创建邮件解析器实例
func NewEmailParser() *EmailParser {
	return &EmailParser{}
}

// ParseSubject 解析邮件主题，提取关键字和转发对象
// 格式: 指定关键字 - 转发对象名字
func (ep *EmailParser) ParseSubject(subject string) *ParseResult {
	result := &ParseResult{
		IsValid: false,
	}

	// 移除主题前后的空白字符
	subject = strings.TrimSpace(subject)
	
	// 使用正则表达式匹配格式: 关键字 - 转发对象
	// 支持多种分隔符: - 、 — 、 - 
	re := regexp.MustCompile(`^(.+?)\s*[-—–]\s*(.+)$`)
	matches := re.FindStringSubmatch(subject)
	
	if len(matches) == 3 {
		keyword := strings.TrimSpace(matches[1])
		targetName := strings.TrimSpace(matches[2])
		
		// 验证关键字和转发对象名称不为空
		if keyword != "" && targetName != "" {
			result.Keyword = keyword
			result.TargetName = targetName
			result.IsValid = true
		}
	}

	return result
}

// IsKeywordMatch 检查关键字是否匹配
func (ep *EmailParser) IsKeywordMatch(subject, keywords string) bool {
	if keywords == "" {
		return false
	}

	// 分割关键字（支持逗号分隔）
	keywordList := strings.Split(keywords, ",")
	subjectLower := strings.ToLower(subject)
	
	for _, keyword := range keywordList {
		keyword = strings.TrimSpace(strings.ToLower(keyword))
		if keyword != "" && strings.Contains(subjectLower, keyword) {
			return true
		}
	}
	
	return false
}

// ExtractKeywords 从主题中提取可能的关键字
func (ep *EmailParser) ExtractKeywords(subject string) []string {
	var keywords []string
	
	// 简单的关键字提取逻辑
	// 可以根据业务需求扩展
	words := strings.Fields(subject)
	
	for _, word := range words {
		word = strings.TrimSpace(word)
		// 过滤掉常见的无意义词汇
		if len(word) > 2 && !ep.isCommonWord(word) {
			keywords = append(keywords, word)
		}
	}
	
	return keywords
}

// isCommonWord 检查是否为常见无意义词汇
func (ep *EmailParser) isCommonWord(word string) bool {
	commonWords := []string{
		"the", "and", "or", "but", "in", "on", "at", "to", "for", "of", "with", "by",
		"是", "的", "了", "在", "有", "和", "与", "或", "但", "如果", "因为", "所以",
		"re:", "fw:", "fwd:", "回复:", "转发:",
	}
	
	wordLower := strings.ToLower(word)
	for _, common := range commonWords {
		if wordLower == common {
			return true
		}
	}
	
	return false
}