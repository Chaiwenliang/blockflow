package main

import (
	"encoding/json"
	"fmt"
	"os"

	"blockflow/blocks"
	"blockflow/engine"
)

func main() {
	// 注册所有内置 Block
	blocks.RegisterAll()

	// 解析命令行参数
	args := os.Args[1:]

	if len(args) == 0 {
		engine.PrintBanner()
		fmt.Println("用法:")
		fmt.Println("  blockflow run <pipeline.json>    执行 pipeline")
		fmt.Println("  blockflow list                   列出可用积木块")
		fmt.Println("  blockflow version                查看版本")
		return
	}

	switch args[0] {
	case "run":
		if len(args) < 2 {
			fmt.Println("❌ 请指定 pipeline 文件: blockflow run <pipeline.json>")
			return
		}
		runPipeline(args[1])

	case "list":
		engine.PrintBanner()

	case "version":
		fmt.Println("BlockFlow v0.1.0")

	default:
		fmt.Printf("❌ 未知命令: %s\n", args[0])
		fmt.Println("可用命令: run, list, version")
	}
}

func runPipeline(pipelinePath string) {
	// 1. 加载 pipeline 配置
	config, err := engine.LoadPipeline(pipelinePath)
	if err != nil {
		fmt.Printf("❌ 加载 pipeline 失败: %v\n", err)
		return
	}

	// 2. 创建引擎
	eng := engine.New(config)

	// 3. 执行 pipeline（从空记录开始，第一个 block 应该是 input）
	records, err := eng.Run(nil)
	if err != nil {
		fmt.Printf("❌ Pipeline 执行失败: %v\n", err)
		os.Exit(1)
	}

	// 4. 打印最终结果
	fmt.Println("╔══════════════════════════════════════════════╗")
	fmt.Println("║     ✅ Pipeline 执行完成！                     ║")
	fmt.Println("╚══════════════════════════════════════════════╝")

	active := 0
	for _, r := range records {
		if !r.Skipped {
			active++
		}
	}
	fmt.Printf("  📤 最终输出: %d 条\n", active)

	// 5. 保存统计
	outputDir := "./output"
	// 尝试从 pipeline 中获取输出目录
	for _, step := range config.Steps {
		if step.Block == "output.json" || step.Block == "output.jsonl" || step.Block == "output.csv" {
			if path, ok := step.Config["path"].(string); ok {
				outputDir = dir(path)
			}
		}
	}
	eng.SaveStats(outputDir)

	// 6. 打印几条示例结果
	fmt.Println("\n  📋 结果预览（前 5 条）：")
	count := 0
	for _, r := range records {
		if r.Skipped {
			continue
		}
		if count >= 5 {
			break
		}
		label := fmt.Sprintf("%v", r.Fields["label"])
		confidence := fmt.Sprintf("%.2f", r.Fields["confidence"])
		text := r.GetString("text")
		if len(text) > 30 {
			text = text[:30] + "..."
		}
		fmt.Printf("    [%s] (%s) %s\n", label, confidence, text)
		count++
	}
}

func dir(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' {
			return path[:i]
		}
	}
	return "."
}

// 确保使用了 blocks 包（触发 init 注册）
var _ = json.Marshal
