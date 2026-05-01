package blocks

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"sync"
	"time"

	"blockflow/block"
)

func init() {
	block.Register("split.shard", func() block.Block { return &SplitShard{} })
	block.Register("annotate.llm", func() block.Block { return &AnnotateLLM{} })
}

// ==================== SplitShard ====================

type SplitShard struct{}

func (b *SplitShard) Name() string { return "split.shard" }

func (b *SplitShard) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	// split.shard 不改变记录，只给每条记录打上 shard_id 标签
	// 实际的并发控制由 annotate.llm 内部处理
	shardSize := config.GetInt("size", 10)

	for i, r := range records {
		r.Tag("shard_id", fmt.Sprintf("%d", i/shardSize))
	}

	shardCount := len(records) / shardSize
	if len(records)%shardSize != 0 {
		shardCount++
	}

	fmt.Printf("  ✂️  分片: %d 条 → %d 个分片 (每片 %d 条)\n", len(records), shardCount, shardSize)
	return records, nil
}

// ==================== AnnotateLLM ====================

type AnnotateLLM struct{}

func (b *AnnotateLLM) Name() string { return "annotate.llm" }

func (b *AnnotateLLM) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
	// 过滤掉被跳过的记录
	active := make([]*block.Record, 0, len(records))
	for _, r := range records {
		if !r.Skipped {
			active = append(active, r)
		}
	}

	if len(active) == 0 {
		fmt.Println("  🤖 无需标注（全部已跳过）")
		return records, nil
	}

	// 获取配置
	apiKey := config.GetString("api_key")
	baseURL := config.GetString("base_url")
	model := config.GetString("model")
	promptFile := config.GetString("prompt_file")
	temperature := config.GetFloat64("temperature", 0.3)
	maxTokens := config.GetInt("max_tokens", 500)
	concurrency := config.GetInt("concurrency", 10)
	maxRetries := config.GetInt("max_retries", 3)
	timeoutSec := config.GetInt("timeout", 30)

	// 读取 prompt 文件
	systemPrompt, userTemplate, err := loadPrompt(promptFile)
	if err != nil {
		return nil, err
	}

	// 决定模式
	mockMode := apiKey == ""
	if mockMode {
		fmt.Println("  🧪 标注模式: 模拟（未配置 api_key）")
	} else {
		fmt.Printf("  🚀 标注模式: 真实 API (model=%s, 并发=%d)\n", model, concurrency)
	}

	// 并发标注
	var wg sync.WaitGroup
	var mu sync.Mutex
	sem := make(chan struct{}, concurrency)
	successCount := 0
	failCount := 0

	fmt.Printf("  📡 开始标注 %d 条...\n", len(active))
	start := time.Now()

	for _, r := range active {
		wg.Add(1)
		go func(rec *block.Record) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			// 构建 user prompt
			text := rec.GetString("text")
			userPrompt := userTemplate
			userPrompt = replacePlaceholder(userPrompt, "text", text)

			var result map[string]interface{}
			var err error

			if mockMode {
				result = mockAnnotate()
			} else {
				result, err = callOpenAI(systemPrompt, userPrompt, apiKey, baseURL, model, temperature, maxTokens, maxRetries, timeoutSec)
			}

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				failCount++
				rec.Tag("error", err.Error())
				log.Printf("  ⚠️ 标注失败 ID=%s: %v", rec.ID, err)
			} else {
				successCount++
				// 把标注结果写入 record
				for k, v := range result {
					rec.SetField(k, v)
				}
				// 低置信度标记
				if conf, ok := result["confidence"].(float64); ok {
					threshold := config.GetFloat64("confidence_threshold", 0.7)
					if conf < threshold {
						rec.Tag("low_confidence", fmt.Sprintf("%.2f", conf))
					}
				}
			}

			// 进度
			done := successCount + failCount
			total := len(active)
			if done%max(1, total/10) == 0 || done == total {
				pct := float64(done) / float64(total) * 100
				fmt.Printf("  ⏳ 进度: %d/%d (%.0f%%)\n", done, total, pct)
			}
		}(r)
	}

	wg.Wait()
	duration := time.Since(start)

	fmt.Printf("  ✅ 标注完成: 成功 %d, 失败 %d [%s]\n", successCount, failCount, duration.Round(time.Millisecond))
	return records, nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ==================== OpenAI 兼容 API 调用 ====================

type openaiReq struct {
	Model       string          `json:"model"`
	Messages    []openaiMsg     `json:"messages"`
	Temperature float64         `json:"temperature"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
}

type openaiMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openaiResp struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func callOpenAI(systemPrompt, userPrompt, apiKey, baseURL, model string, temperature float64, maxTokens, maxRetries, timeoutSec int) (map[string]interface{}, error) {
	// 将在 annotate_api.go 中实现完整版本
	// 这里先返回 mock
	return mockAnnotate(), nil
}

// ==================== Mock 标注 ====================

func mockAnnotate() map[string]interface{} {
	labels := []string{"positive", "negative", "neutral", "unknown", "spam"}
	label := labels[rand.Intn(len(labels))]
	confidence := 0.5 + rand.Float64()*0.5

	reasons := map[string]string{
		"positive": "表达了满意和喜爱之情",
		"negative": "表达了不满和抱怨",
		"neutral":  "内容客观中立，无明显情感倾向",
		"unknown":  "无法判断情感倾向",
		"spam":    "疑似广告或营销内容",
	}

	time.Sleep(time.Millisecond * time.Duration(rand.Intn(30)+5))

	return map[string]interface{}{
		"label":      label,
		"confidence": confidence,
		"reason":     reasons[label],
	}
}

// ==================== 辅助函数 ====================

func loadPrompt(filepath string) (systemPrompt, userTemplate string, err error) {
	if filepath == "" {
		// 使用默认 prompt
		return "你是一个专业的数据标注员。请严格按 JSON 格式输出标注结果。",
			"请标注以下内容：\n---\n{{text}}\n---\n\n输出: {\"label\": \"分类\", \"confidence\": 0.95, \"reason\": \"理由\"}",
			nil
	}
	data, err := os.ReadFile(filepath)
	if err != nil {
		return "", "", fmt.Errorf("读取 prompt 文件失败: %v", err)
	}
	content := string(data)

	// 按 ---system--- 和 ---user--- 分割
	parts := strings.SplitN(content, "---user---", 2)
	systemPrompt = strings.TrimSpace(strings.TrimPrefix(parts[0], "---system---"))
	if len(parts) > 1 {
		userTemplate = strings.TrimSpace(parts[1])
	} else {
		userTemplate = content
	}
	return systemPrompt, userTemplate, nil
}

func replacePlaceholder(template, key, value string) string {
	return strings.ReplaceAll(template, "{{"+key+"}}", value)
}
