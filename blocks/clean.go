package blocks

import (
	"fmt"
	"regexp"
	"strings"

	"blockflow/block"
)

func init() {
	block.Register("clean.empty", func() block.Block { return &CleanEmpty{} })
	block.Register("clean.dedup", func() block.Block { return &CleanDedup{} })
	block.Register("clean.length", func() block.Block { return &CleanLength{} })
	block.Register("clean.regex", func() block.Block { return &CleanRegex{} })
}

// ==================== CleanEmpty ====================

type CleanEmpty struct{}

func (b *CleanEmpty) Name() string { return "clean.empty" }

func (b *CleanEmpty) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	field := config.GetString("field")
	if field == "" {
		field = "text"
	}

	var result []*block.Record
	skipped := 0
	for _, r := range records {
		val := r.GetString(field)
		if strings.TrimSpace(val) == "" {
			skipped++
			r.Skipped = true
			r.Tag("clean_reason", "empty")
		}
		result = append(result, r)
	}

	fmt.Printf("  🧹 去空: 跳过 %d 条\n", skipped)
	return result, nil
}

// ==================== CleanDedup ====================

type CleanDedup struct{}

func (b *CleanDedup) Name() string { return "clean.dedup" }

func (b *CleanDedup) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	field := config.GetString("field")
	if field == "" {
		field = "text"
	}

	seen := make(map[string]bool)
	var result []*block.Record
	skipped := 0

	for _, r := range records {
		val := strings.TrimSpace(r.GetString(field))
		if val == "" {
			result = append(result, r)
			continue
		}
		if seen[val] {
			skipped++
			r.Skipped = true
			r.Tag("clean_reason", "duplicate")
		} else {
			seen[val] = true
		}
		result = append(result, r)
	}

	fmt.Printf("  🧹 去重: 跳过 %d 条\n", skipped)
	return result, nil
}

// ==================== CleanLength ====================

type CleanLength struct{}

func (b *CleanLength) Name() string { return "clean.length" }

func (b *CleanLength) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	field := config.GetString("field")
	if field == "" {
		field = "text"
	}
	minLen := config.GetInt("min", 0)
	maxLen := config.GetInt("max", 100000)

	var result []*block.Record
	skipped := 0

	for _, r := range records {
		length := len([]rune(r.GetString(field))) // 用 rune 计算字符数（支持中文）
		if length < minLen {
			skipped++
			r.Skipped = true
			r.Tag("clean_reason", fmt.Sprintf("too_short(%d)", length))
		} else if length > maxLen {
			skipped++
			r.Skipped = true
			r.Tag("clean_reason", fmt.Sprintf("too_long(%d)", length))
		}
		result = append(result, r)
	}

	fmt.Printf("  🧹 长度过滤 (min=%d, max=%d): 跳过 %d 条\n", minLen, maxLen, skipped)
	return result, nil
}

// ==================== CleanRegex ====================

type CleanRegex struct{}

func (b *CleanRegex) Name() string { return "clean.regex" }

func (b *CleanRegex) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	field := config.GetString("field")
	if field == "" {
		field = "text"
	}
	pattern := config.GetString("pattern")
	if pattern == "" {
		return records, nil
	}
	replace := config.GetString("replace")

	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("正则表达式错误: %v", err)
	}

	count := 0
	for _, r := range records {
		val := r.GetString(field)
		newVal := re.ReplaceAllString(val, replace)
		if newVal != val {
			r.SetField(field, newVal)
			count++
		}
	}

	fmt.Printf("  🧹 正则替换 (pattern=%s): 处理 %d 条\n", pattern, count)
	return records, nil
}
