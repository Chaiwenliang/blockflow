package block

import (
	"encoding/json"
	"fmt"
)

// Config Block 的配置
type Config map[string]interface{}

// GetString 从配置中获取字符串
func (c Config) GetString(key string) string {
	v, ok := c[key]
	if !ok {
		return ""
	}
	s, _ := v.(string)
	return s
}

// GetInt 从配置中获取整数
func (c Config) GetInt(key string, defaultVal int) int {
	v, ok := c[key]
	if !ok {
		return defaultVal
	}
	switch n := v.(type) {
	case int:
		return n
	case float64:
		return int(n)
	case json.Number:
		i, _ := n.Int64()
		return int(i)
	}
	return defaultVal
}

// GetFloat64 从配置中获取浮点数
func (c Config) GetFloat64(key string, defaultVal float64) float64 {
	v, ok := c[key]
	if !ok {
		return defaultVal
	}
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	}
	return defaultVal
}

// GetBool 从配置中获取布尔值
func (c Config) GetBool(key string, defaultVal bool) bool {
	v, ok := c[key]
	if !ok {
		return defaultVal
	}
	b, _ := v.(bool)
	return b
}

// GetStringSlice 从配置中获取字符串数组
func (c Config) GetStringSlice(key string) []string {
	v, ok := c[key]
	if !ok {
		return nil
	}
	switch s := v.(type) {
	case []interface{}:
		result := make([]string, len(s))
		for i, item := range s {
			result[i], _ = item.(string)
		}
		return result
	case []string:
		return s
	}
	return nil
}

// Block 接口 — 所有积木块必须实现
type Block interface {
	// Name 返回 block 名称（如 "input.json", "clean.dedup"）
	Name() string

	// Execute 执行处理逻辑
	//   records: 上游传入的记录流
	//   config:  用户在 pipeline 中配置的参数
	//   返回: 处理后的记录流
	Execute(records []*Record, config Config) ([]*Record, error)
}

// BlockFactory 创建 Block 的工厂函数
type BlockFactory func() Block

// Registry Block 注册表
var Registry = make(map[string]BlockFactory)

// Register 注册一个 Block
func Register(name string, factory BlockFactory) {
	if _, exists := Registry[name]; exists {
		panic(fmt.Sprintf("block %q already registered", name))
	}
	Registry[name] = factory
}

// Create 创建一个 Block 实例
func Create(name string) (Block, error) {
	factory, ok := Registry[name]
	if !ok {
		return nil, fmt.Errorf("unknown block: %q", name)
	}
	return factory(), nil
}

// List 列出所有已注册的 Block
func List() []string {
	names := make([]string, 0, len(Registry))
	for name := range Registry {
		names = append(names, name)
	}
	return names
}
