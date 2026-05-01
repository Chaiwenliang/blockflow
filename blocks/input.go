package blocks

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"strings"

	"blockflow/block"
)

func init() {
	block.Register("input.json", func() block.Block { return &InputJSON{} })
	block.Register("input.csv", func() block.Block { return &InputCSV{} })
}

// ==================== InputJSON ====================

type InputJSON struct{}

func (b *InputJSON) Name() string { return "input.json" }

func (b *InputJSON) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	path := config.GetString("path")
	if path == "" {
		return nil, fmt.Errorf("缺少配置: path")
	}

	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}

	// 支持两种格式：数组 或 单条对象
	var items []map[string]interface{}
	if err := json.Unmarshal(data, &items); err != nil {
		// 尝试单条对象
		var single map[string]interface{}
		if err2 := json.Unmarshal(data, &single); err2 != nil {
			return nil, fmt.Errorf("JSON 格式错误: %v", err)
		}
		items = []map[string]interface{}{single}
	}

	idField := config.GetString("id_field")
	if idField == "" {
		idField = "id"
	}

	result := make([]*block.Record, 0, len(items))
	for i, item := range items {
		id := fmt.Sprintf("%d", i+1)
		if v, ok := item[idField]; ok {
			id = fmt.Sprintf("%v", v)
		}
		rec := block.NewRecord(id, item)
		result = append(result, rec)
	}

	fmt.Printf("  📄 读取 %d 条记录 (JSON)\n", len(result))
	return result, nil
}

// ==================== InputCSV ====================

type InputCSV struct{}

func (b *InputCSV) Name() string { return "input.csv" }

func (b *InputCSV) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	path := config.GetString("path")
	if path == "" {
		return nil, fmt.Errorf("缺少配置: path")
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %v", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("读取 CSV 表头失败: %v", err)
	}

	// 读取所有行
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("读取 CSV 数据失败: %v", err)
	}

	result := make([]*block.Record, 0, len(rows))
	for i, row := range rows {
		fields := make(map[string]interface{})
		for j, header := range headers {
			if j < len(row) {
				fields[strings.TrimSpace(header)] = strings.TrimSpace(row[j])
			}
		}
		rec := block.NewRecord(fmt.Sprintf("%d", i+1), fields)
		result = append(result, rec)
	}

	fmt.Printf("  📄 读取 %d 条记录 (CSV, %d 列)\n", len(result), len(headers))
	return result, nil
}
