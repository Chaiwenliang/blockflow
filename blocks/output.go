package blocks

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"sort"
	"strings"

	"blockflow/block"
)

func init() {
	block.Register("output.json", func() block.Block { return &OutputJSON{} })
	block.Register("output.jsonl", func() block.Block { return &OutputJSONL{} })
	block.Register("output.csv", func() block.Block { return &OutputCSV{} })
	block.Register("output.stats", func() block.Block { return &OutputStats{} })
}

// ==================== OutputJSON ====================

type OutputJSON struct{}

func (b *OutputJSON) Name() string { return "output.json" }

func (b *OutputJSON) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	path := config.GetString("path")
	if path == "" {
		path = "./output/result.json"
	}

	// 只输出非跳过的记录
	active := filterActive(records)
	data, _ := json.MarshalIndent(active, "", "  ")

	os.MkdirAll(dir(path), 0755)
	if err := ioutil.WriteFile(path, data, 0644); err != nil {
		return nil, fmt.Errorf("写入文件失败: %v", err)
	}

	fmt.Printf("  💾 保存 %d 条 → %s\n", len(active), path)
	return records, nil
}

// ==================== OutputJSONL ====================

type OutputJSONL struct{}

func (b *OutputJSONL) Name() string { return "output.jsonl" }

func (b *OutputJSONL) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	path := config.GetString("path")
	if path == "" {
		path = "./output/result.jsonl"
	}

	active := filterActive(records)
	var lines []string
	for _, r := range active {
		line, _ := json.Marshal(r)
		lines = append(lines, string(line))
	}

	os.MkdirAll(dir(path), 0755)
	if err := ioutil.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0644); err != nil {
		return nil, fmt.Errorf("写入文件失败: %v", err)
	}

	fmt.Printf("  💾 保存 %d 条 → %s\n", len(active), path)
	return records, nil
}

// ==================== OutputCSV ====================

type OutputCSV struct{}

func (b *OutputCSV) Name() string { return "output.csv" }

func (b *OutputCSV) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	path := config.GetString("path")
	if path == "" {
		path = "./output/result.csv"
	}
	fields := config.GetStringSlice("fields")

	active := filterActive(records)
	if len(active) == 0 {
		fmt.Println("  💾 无数据可保存")
		return records, nil
	}

	// 自动检测字段
	if len(fields) == 0 {
		seen := make(map[string]bool)
		for _, r := range active {
			for k := range r.Fields {
				if !seen[k] {
					fields = append(fields, k)
					seen[k] = true
				}
			}
		}
		sort.Strings(fields)
	}

	// 构建 CSV
	var lines []string
	lines = append(lines, strings.Join(fields, ","))
	for _, r := range active {
		var vals []string
		for _, f := range fields {
			val := fmt.Sprintf("%v", r.Fields[f])
			// 简单转义
			if strings.Contains(val, ",") || strings.Contains(val, "\"") || strings.Contains(val, "\n") {
				val = `"` + strings.ReplaceAll(val, `"`, `""`) + `"`
			}
			vals = append(vals, val)
		}
		lines = append(lines, strings.Join(vals, ","))
	}

	os.MkdirAll(dir(path), 0755)
	if err := ioutil.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0644); err != nil {
		return nil, fmt.Errorf("写入文件失败: %v", err)
	}

	fmt.Printf("  💾 保存 %d 条 → %s (%d 列)\n", len(active), path, len(fields))
	return records, nil
}

// ==================== OutputStats ====================

type OutputStats struct{}

func (b *OutputStats) Name() string { return "output.stats" }

func (b *OutputStats) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	active := filterActive(records)

	// 统计 label 分布
	labelDist := make(map[string]int)
	lowConf := 0
	errors := 0
	for _, r := range active {
		if label, ok := r.Fields["label"].(string); ok {
			labelDist[label]++
		}
		if r.HasTag("low_confidence") {
			lowConf++
		}
		if r.HasTag("error") {
			errors++
		}
	}

	// 打印统计
	fmt.Println("  📊 标注统计：")
	fmt.Printf("     总计: %d 条\n", len(active))
	fmt.Printf("     错误: %d 条\n", errors)
	fmt.Printf("     低置信度: %d 条\n", lowConf)
	fmt.Println("     类别分布:")
	for label, count := range labelDist {
		pct := float64(count) / float64(len(active)) * 100
		fmt.Printf("       %-15s %d 条 (%.1f%%)\n", label, count, pct)
	}

	return records, nil
}

// ==================== 辅助函数 ====================

func filterActive(records []*block.Record) []*block.Record {
	var active []*block.Record
	for _, r := range records {
		if !r.Skipped {
			active = append(active, r)
		}
	}
	return active
}

func dir(path string) string {
	i := strings.LastIndex(path, "/")
	if i >= 0 {
		return path[:i]
	}
	return "."
}
