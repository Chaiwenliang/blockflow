package blocks

// RegisterAll 注册所有内置 Block
func RegisterAll() {
	// input.go 中已通过 init() 自动注册
	// clean.go 中已通过 init() 自动注册
	// annotate.go 中已通过 init() 自动注册
	// validate.go 中已通过 init() 自动注册
	// output.go 中已通过 init() 自动注册
	// 这里只是确保 blocks 包被引用
}
