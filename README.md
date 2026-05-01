# BlockFlow

> 模块化 AI 数据处理工作流引擎

通过可组合的积木块（Block）搭建数据处理 Pipeline，支持 AI 标注、数据清洗、质量检查等场景。

## 核心理念

```
AI 只做需要"理解力"的事（生成 prompt、质检判断）
其余全部由确定性工作流执行（清洗、切片、调度、校验、保存）
```

## 架构

```
┌─────────────────────────────────────────────┐
│  用户：选积木块 → 拼 pipeline.json → 跑     │
└──────────────────┬──────────────────────────┘
                   ▼
┌─────────────────────────────────────────────┐
│  BlockFlow 引擎（Go 单二进制）               │
│                                             │
│  input → clean → split → annotate →         │
│  validate → check → output                  │
│                                             │
│  Record 在 Block 之间流转                    │
│  Skipped 标记贯穿清洗链路                    │
└─────────────────────────────────────────────┘
```

## 快速开始

### 编译

```bash
go build -o blockflow .
```

### 查看可用积木块

```bash
./blockflow list
```

### 运行示例

```bash
./blockflow run examples/pipeline.json
```

### 使用真实 API

在 pipeline.json 的 `annotate.llm` 步骤中配置 API 参数：

```json
{
  "block": "annotate.llm",
  "config": {
    "api_key": "your-api-key",
    "base_url": "https://api.openai.com/v1",
    "model": "gpt-4o-mini",
    "concurrency": 10,
    "confidence_threshold": 0.7
  }
}
```

未配置 `api_key` 时自动进入 Mock 模式（模拟标注，用于测试）。

## Pipeline 配置

Pipeline 通过 JSON 文件定义，示例：

```json
{
  "name": "电商评论情感分析",
  "steps": [
    {
      "block": "input.json",
      "config": { "path": "./data/reviews.json" }
    },
    {
      "block": "clean.empty",
      "config": { "field": "text" }
    },
    {
      "block": "clean.dedup",
      "config": { "field": "text" }
    },
    {
      "block": "clean.length",
      "config": { "field": "text", "min": 5, "max": 5000 }
    },
    {
      "block": "split.shard",
      "config": { "size": 10 }
    },
    {
      "block": "annotate.llm",
      "config": {
        "concurrency": 20,
        "confidence_threshold": 0.7
      }
    },
    {
      "block": "validate.schema",
      "config": {
        "on_fail": "tag",
        "rules": [
          { "field": "label", "type": "string", "required": true },
          { "field": "confidence", "type": "float", "min": 0, "max": 1 }
        ]
      }
    },
    {
      "block": "output.json",
      "config": { "path": "./output/result.json" }
    }
  ]
}
```

## 内置积木块

### 📥 输入

| Block | 说明 | 配置 |
|-------|------|------|
| `input.json` | 读取 JSON 文件 | `path`, `id_field` |
| `input.csv` | 读取 CSV 文件 | `path` |

### 🧹 清洗

| Block | 说明 | 配置 |
|-------|------|------|
| `clean.empty` | 去除空值 | `field` |
| `clean.dedup` | 去重 | `field` |
| `clean.length` | 按长度过滤 | `field`, `min`, `max` |
| `clean.regex` | 正则替换 | `field`, `pattern`, `replace` |

### ✂️ 拆分 & 标注

| Block | 说明 | 配置 |
|-------|------|------|
| `split.shard` | 数据分片 | `size` |
| `annotate.llm` | LLM 并发标注 | `api_key`, `base_url`, `model`, `prompt_file`, `concurrency`, `temperature`, `max_tokens`, `confidence_threshold` |

### ✅ 校验

| Block | 说明 | 配置 |
|-------|------|------|
| `validate.schema` | 格式校验 | `on_fail`（tag/drop/stop）, `rules` |

### 📤 输出

| Block | 说明 | 配置 |
|-------|------|------|
| `output.json` | 保存为 JSON | `path` |
| `output.jsonl` | 保存为 JSONL | `path` |
| `output.csv` | 保存为 CSV | `path`, `fields` |
| `output.stats` | 打印统计信息 | - |

## 输入数据格式

JSON 格式，每条数据包含 `id` 和业务字段：

```json
[
  { "id": "1", "text": "这个商品很好用" },
  { "id": "2", "text": "质量太差了" }
]
```

## 标注输出格式

每条数据自动附加标注结果：

```json
{
  "id": "1",
  "text": "这个商品很好用",
  "label": "positive",
  "confidence": 0.95,
  "reason": "表达了满意之情"
}
```

## 运行输出

每次运行自动生成：

```
output/
├── result.json      # 标注结果
├── stats.json       # 运行统计（JSON）
└── report.txt       # 可读报告
```

## 项目结构

```
blockflow/
├── main.go              # CLI 入口
├── block/
│   ├── block.go         # Block 接口 + 注册表
│   └── record.go        # Record 数据结构
├── engine/
│   └── engine.go        # Pipeline 引擎
├── blocks/              # 内置积木块
│   ├── input.go
│   ├── clean.go
│   ├── annotate.go
│   ├── validate.go
│   └── output.go
└── examples/
    ├── data.json        # 示例数据
    └── pipeline.json    # 示例 Pipeline
```

## 自定义 Block

实现 `Block` 接口并注册：

```go
package blocks

import "blockflow/block"

type MyBlock struct{}

func (b *MyBlock) Name() string { return "my.block" }

func (b *MyBlock) Execute(records []*block.Record, config block.Config) ([]*block.Record, error) {
    // 处理逻辑
    return records, nil
}

func init() {
    block.Register("my.block", func() block.Block { return &MyBlock{} })
}
```

## License

MIT
