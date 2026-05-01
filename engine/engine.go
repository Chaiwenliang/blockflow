package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"blockflow/block"
)

// Step pipeline 中的一个步骤
type Step struct {
	Block string                 `json:"block"`
	Config block.Config          `json:"config,omitempty"`
}

// PipelineConfig pipeline 配置
type PipelineConfig struct {
	Name     string `json:"name"`
	Steps    []Step `json:"steps"`
}

// Engine pipeline 引擎
type Engine struct {
	Config PipelineConfig
	Stats  block.RunStats
}

// New 创建引擎
func New(config PipelineConfig) *Engine {
	return &Engine{
		Config: config,
		Stats: block.RunStats{
			RunID:     fmt.Sprintf("run_%s", time.Now().Format("20060102_150405")),
			StartTime: time.Now(),
		},
	}
}

// Run 执行 pipeline
func (e *Engine) Run(inputRecords []*block.Record) ([]*block.Record, error) {
	fmt.Printf("╔══════════════════════════════════════════════╗\n")
	fmt.Printf("║          🔗 BlockFlow Pipeline                 ║\n")
	fmt.Printf("╚══════════════════════════════════════════════╝\n")
	if e.Config.Name != "" {
		fmt.Printf("  📋 Pipeline: %s\n", e.Config.Name)
	}
	fmt.Printf("  🆔 Run ID:   %s\n", e.Stats.RunID)
	fmt.Printf("  📦 Steps:    %d 个\n", len(e.Config.Steps))
	fmt.Printf("  📥 Input:    %d 条\n", len(inputRecords))
	fmt.Println()

	records := inputRecords

	for i, step := range e.Config.Steps {
		stepNum := i + 1
		fmt.Printf("━━━ Step %d/%d: %s ━━━\n", stepNum, len(e.Config.Steps), step.Block)

		// 创建 block 实例
		b, err := block.Create(step.Block)
		if err != nil {
			return nil, fmt.Errorf("Step %d: %v", stepNum, err)
		}

		// 执行
		start := time.Now()
		output, err := b.Execute(records, step.Config)
		duration := time.Since(start)

		// 统计
		stats := block.Stats{
			BlockName:    step.Block,
			InputCount:   len(records),
			OutputCount:  len(output),
			Duration:     duration.String(),
			Details:      make(map[string]int),
		}

		// 计算跳过和错误
		for _, r := range output {
			if r.Skipped {
				stats.SkippedCount++
			}
			if r.HasTag("error") {
				stats.ErrorCount++
			}
		}

		e.Stats.BlockStats = append(e.Stats.BlockStats, stats)

		// 打印结果
		if err != nil {
			fmt.Printf("  ❌ 失败: %v\n", err)
			return nil, fmt.Errorf("Step %d (%s): %v", stepNum, step.Block, err)
		}

		fmt.Printf("  ✅ %d → %d 条", stats.InputCount, stats.OutputCount)
		if stats.SkippedCount > 0 {
			fmt.Printf(" (跳过 %d)", stats.SkippedCount)
		}
		if stats.ErrorCount > 0 {
			fmt.Printf(" (错误 %d)", stats.ErrorCount)
		}
		fmt.Printf(" [%s]\n", duration.Round(time.Millisecond))
		fmt.Println()

		records = output
	}

	// 最终统计
	e.Stats.EndTime = time.Now()
	e.Stats.Duration = e.Stats.EndTime.Sub(e.Stats.StartTime).String()
	e.Stats.TotalIn = len(inputRecords)
	e.Stats.TotalOut = len(records)
	for _, s := range e.Stats.BlockStats {
		e.Stats.TotalError += s.ErrorCount
	}

	return records, nil
}

// SaveStats 保存运行统计
func (e *Engine) SaveStats(dir string) error {
	os.MkdirAll(dir, 0755)

	// 保存统计 JSON
	data, _ := json.MarshalIndent(e.Stats, "", "  ")
	if err := os.WriteFile(dir+"/stats.json", data, 0644); err != nil {
		return err
	}

	// 保存可读报告
	var report string
	report += fmt.Sprintf("╔══════════════════════════════════════════════╗\n")
	report += fmt.Sprintf("║        📊 BlockFlow 运行报告                  ║\n")
	report += fmt.Sprintf("╚══════════════════════════════════════════════╝\n\n")
	report += fmt.Sprintf("Pipeline: %s\n", e.Config.Name)
	report += fmt.Sprintf("Run ID:   %s\n", e.Stats.RunID)
	report += fmt.Sprintf("开始:     %s\n", e.Stats.StartTime.Format("2006-01-02 15:04:05"))
	report += fmt.Sprintf("结束:     %s\n", e.Stats.EndTime.Format("2006-01-02 15:04:05"))
	report += fmt.Sprintf("总耗时:   %s\n\n", e.Stats.Duration)
	report += fmt.Sprintf("输入: %d 条 → 输出: %d 条 | 错误: %d\n\n", e.Stats.TotalIn, e.Stats.TotalOut, e.Stats.TotalError)

	report += "各步骤明细：\n"
	report += "─────────────────────────────────────────\n"
	for _, s := range e.Stats.BlockStats {
		report += fmt.Sprintf("  %-25s %4d → %-4d [%s]\n", s.BlockName, s.InputCount, s.OutputCount, s.Duration)
	}

	os.WriteFile(dir+"/report.txt", []byte(report), 0644)
	return nil
}

// LoadPipeline 从 JSON 文件加载 pipeline 配置
func LoadPipeline(filepath string) (PipelineConfig, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return PipelineConfig{}, fmt.Errorf("读取 pipeline 文件失败: %v", err)
	}

	var config PipelineConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return PipelineConfig{}, fmt.Errorf("解析 pipeline 文件失败: %v", err)
	}

	if len(config.Steps) == 0 {
		return PipelineConfig{}, fmt.Errorf("pipeline 为空，至少需要 1 个 step")
	}

	return config, nil
}

// PrintBanner 打印所有可用 Block
func PrintBanner() {
	blocks := block.List()
	fmt.Println("╔══════════════════════════════════════════════╗")
	fmt.Println("║          🔗 BlockFlow v0.1                   ║")
	fmt.Println("╚══════════════════════════════════════════════╝")
	fmt.Printf("\n  可用积木块 (%d 个)：\n\n", len(blocks))
	for _, name := range blocks {
		fmt.Printf("    • %s\n", name)
	}
	fmt.Println()
}
