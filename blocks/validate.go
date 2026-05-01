package blocks

import (
	"fmt"
	"strings"

	"blockflow/block"
)

func init() {
	block.Register("validate.schema", func() block.Block { return &ValidateSchema{} })
}

// ==================== ValidateSchema ====================

type ValidateSchema struct{}

func (b *ValidateSchema) Name() string { return "validate.schema" }

func (b *ValidateSchema) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	onFail := config.GetString("on_fail")
	if onFail == "" {
		onFail = "tag" // tag / drop / stop
	}

	// 从 config 中读取校验规则
	// 支持两种写法：
	//   1. rules 数组（在 pipeline.json 中定义）
	//   2. rules_file 引用外部文件
	rules := parseRules(config)

	// 如果没有规则，做基本校验
	if len(rules) == 0 {
		rules = []validateRule{
			{Field: "label", Type: "string", Required: true},
			{Field: "confidence", Type: "float", Min: 0, Max: 1},
		}
	}

	passed := 0
	failed := 0
	dropped := 0

	var result []*block.Record
	for _, r := range records {
		if r.Skipped {
			result = append(result, r)
			continue
		}

		errors := validateRecord(r, rules)
		if len(errors) == 0 {
			passed++
			result = append(result, r)
		} else {
			failed++
			switch onFail {
			case "drop":
				r.Skipped = true
				r.Tag("validate_error", strings.Join(errors, "; "))
				result = append(result, r)
				dropped++
			case "stop":
				return nil, fmt.Errorf("校验失败 (ID=%s): %s", r.ID, strings.Join(errors, "; "))
			default: // tag
				r.Tag("validate_error", strings.Join(errors, "; "))
				result = append(result, r)
			}
		}
	}

	fmt.Printf("  ✅ 校验: 通过 %d, 失败 %d (模式: %s)\n", passed, failed, onFail)
	return result, nil
}

// ==================== 校验规则 ====================

type validateRule struct {
	Field   string   `json:"field"`
	Type    string   `json:"type"`
	Required bool    `json:"required"`
	Allowed []string `json:"allowed,omitempty"`
	Min     float64  `json:"min,omitempty"`
	Max     float64  `json:"max,omitempty"`
}

func parseRules(config block.Config) []validateRule {
	// 从 config["rules"] 解析
	raw, ok := config["rules"]
	if !ok {
		return nil
	}

	// rules 可能是 []interface{}
	items, ok := raw.([]interface{})
	if !ok {
		return nil
	}

	var rules []validateRule
	for _, item := range items {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		rule := validateRule{}
		if v, ok := m["field"].(string); ok {
			rule.Field = v
		}
		if v, ok := m["type"].(string); ok {
			rule.Type = v
		}
		if v, ok := m["required"].(bool); ok {
			rule.Required = v
		}
		if v, ok := m["allowed"].([]interface{}); ok {
			for _, a := range v {
				if s, ok := a.(string); ok {
					rule.Allowed = append(rule.Allowed, s)
				}
			}
		}
		if v, ok := m["min"].(float64); ok {
			rule.Min = v
		}
		if v, ok := m["max"].(float64); ok {
			rule.Max = v
		}
		rules = append(rules, rule)
	}
	return rules
}

func validateRecord(r *block.Record, rules []validateRule) []string {
	var errors []string
	for _, rule := range rules {
		val, exists := r.Fields[rule.Field]

		// 必填检查
		if rule.Required && !exists {
			errors = append(errors, fmt.Sprintf("%s: 缺失", rule.Field))
			continue
		}
		if !exists {
			continue
		}

		// 类型检查
		switch rule.Type {
		case "string":
			if _, ok := val.(string); !ok {
				errors = append(errors, fmt.Sprintf("%s: 应为字符串", rule.Field))
			}
		case "float":
			if f, ok := toFloat(val); ok {
				if rule.Min != 0 && f < rule.Min {
					errors = append(errors, fmt.Sprintf("%s: %.2f < %.2f", rule.Field, f, rule.Min))
				}
				if rule.Max != 0 && f > rule.Max {
					errors = append(errors, fmt.Sprintf("%s: %.2f > %.2f", rule.Field, f, rule.Max))
				}
			} else {
				errors = append(errors, fmt.Sprintf("%s: 应为数字", rule.Field))
			}
		case "int":
			if _, ok := toFloat(val); !ok {
				errors = append(errors, fmt.Sprintf("%s: 应为整数", rule.Field))
			}
		case "bool":
			if _, ok := val.(bool); !ok {
				errors = append(errors, fmt.Sprintf("%s: 应为布尔值", rule.Field))
			}
		}

		// 枚举检查
		if len(rule.Allowed) > 0 {
			strVal := fmt.Sprintf("%v", val)
			found := false
			for _, a := range rule.Allowed {
				if strVal == a {
					found = true
					break
				}
			}
			if !found {
				errors = append(errors, fmt.Sprintf("%s: \"%s\" 不在允许列表 %v 中", rule.Field, strVal, rule.Allowed))
			}
		}
	}
	return errors
}

func toFloat(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}
