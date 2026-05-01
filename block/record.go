package block

import "time"

// Record 流经 pipeline 的每一条数据
type Record struct {
	ID      string                 `json:"id"`
	Fields  map[string]interface{} `json:"fields"`
	Tags    map[string]string      `json:"tags,omitempty"`
	Source  string                 `json:"source,omitempty"`
	Skipped bool                   `json:"skipped,omitempty"`
}

// Stats 每个 Block 的运行统计
type Stats struct {
	BlockName    string         `json:"block_name"`
	InputCount   int            `json:"input_count"`
	OutputCount  int            `json:"output_count"`
	SkippedCount int            `json:"skipped_count"`
	ErrorCount   int            `json:"error_count"`
	Duration     string         `json:"duration"`
	Details      map[string]int `json:"details,omitempty"`
}

// RunStats 整个 pipeline 的运行统计
type RunStats struct {
	RunID      string    `json:"run_id"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
	Duration   string    `json:"duration"`
	BlockStats []Stats   `json:"block_stats"`
	TotalIn    int       `json:"total_in"`
	TotalOut   int       `json:"total_out"`
	TotalError int       `json:"total_error"`
}

// NewRecord 创建一条新记录
func NewRecord(id string, fields map[string]interface{}) *Record {
	if fields == nil {
		fields = make(map[string]interface{})
	}
	return &Record{
		ID:     id,
		Fields: fields,
		Tags:   make(map[string]string),
	}
}

// GetString 获取字符串字段
func (r *Record) GetString(key string) string {
	v, ok := r.Fields[key]
	if !ok {
		return ""
	}
	s, _ := v.(string)
	return s
}

// SetField 设置字段
func (r *Record) SetField(key string, value interface{}) {
	r.Fields[key] = value
}

// Tag 给记录打标签
func (r *Record) Tag(key, value string) {
	r.Tags[key] = value
}

// HasTag 检查是否有某个标签
func (r *Record) HasTag(key string) bool {
	_, ok := r.Tags[key]
	return ok
}

// Clone 克隆记录
func (r *Record) Clone() *Record {
	fields := make(map[string]interface{}, len(r.Fields))
	for k, v := range r.Fields {
		fields[k] = v
	}
	tags := make(map[string]string, len(r.Tags))
	for k, v := range r.Tags {
		tags[k] = v
	}
	return &Record{
		ID:     r.ID,
		Fields: fields,
		Tags:   tags,
		Source: r.Source,
	}
}
