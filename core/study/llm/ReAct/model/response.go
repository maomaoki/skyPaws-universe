package model

// ChatResponse /chat/completions 的响应体（只声明循环用到的字段）。
type ChatResponse struct {
	// Choices 候选回复列表，取第一个
	Choices []struct {
		// Message 模型这一轮返回的消息
		Message Message `json:"message"`
	} `json:"choices"`
}

type Chunk struct {
	// ID 本次流式响应的唯一标识，同一次请求的所有 chunk 共享同一个 ID
	ID string `json:"id"`
	// Object 对象类型，流式下通常是 "chat.completion.chunk"
	Object string `json:"object"`
	// Created 创建时间的 Unix 时间戳（秒）
	Created int64 `json:"created"`
	// Model 实际使用的模型名，服务端可能返回与请求不同的最终模型
	Model string `json:"model"`

	// Choices 候选结果列表。流式下通常只有一个元素，取 Choices[0]
	Choices []struct {
		// Index 候选序号，对应请求里的 n 参数；流式下一般为 0
		Index int `json:"index"`

		// Delta 本 chunk 的增量内容。注意是"增量"不是"全量"，
		// 每个 chunk 只带新产生的一小段，需要按顺序累积拼接
		Delta struct {
			// Role 角色，通常只在第一个 chunk 出现（如 "assistant"），
			// 后续 chunk 为空字符串，不要每次覆盖
			Role string `json:"role"`
			// Content 文本增量片段。普通回复时逐段到达，
			// 工具调用场景下通常为空
			Content string `json:"content"`
			// ToolCalls 工具调用增量的分片列表。
			// 流式下 arguments 是分片到达的，必须按 Index 累积拼接，
			// 不能只取单个 chunk 的值
			ToolCalls []ToolCall `json:"tool_calls"`
		} `json:"delta"`

		// FinishReason 本候选的结束原因，流式下只有最后一个 chunk 非 nil：
		//   nil          → 流未结束，还有后续 chunk
		//   "stop"       → 正常文本回复结束
		//   "tool_calls" → 模型要求调用工具，参数已收齐
		//   "length"     → 达到 max_tokens 被截断
		// 用 *string 是为了区分"字段缺失/null"和"空字符串"，
		// 值类型 string 下 null 和 "" 无法区分
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`

	// Usage token 用量统计。流式下通常只有最后一个 chunk 携带，
	// 前面的 chunk 为 null，所以用指针，通过 != nil 判断是否存在
	Usage *struct {
		// PromptTokens 输入（提示词）消耗的 token 数
		PromptTokens int `json:"prompt_tokens"`
		// CompletionTokens 输出（生成内容）消耗的 token 数
		CompletionTokens int `json:"completion_tokens"`
		// TotalTokens 总 token 数，一般等于 PromptTokens + CompletionTokens
		TotalTokens int `json:"total_tokens"`
		// 统计 命中 缓存
		PromptTokensDetails *struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details,omitempty"`
	} `json:"usage"`
}

type ToolCall struct {
	Index    int    `json:"index"` // 流式分片标识，同一调用的分片 index 相同
	ID       string `json:"id"`    // 第一次分片带 id，后续为空
	Type     string `json:"type"`  // "function"
	Function struct {
		Name      string `json:"name"`      // 第一次分片带 name
		Arguments string `json:"arguments"` // 分片累积的 JSON 字符串
	} `json:"function"`
}

// ToolCallAcc 流式分片累积后的一次完整工具调用。
// Arguments 用 string 而不是 strings.Builder，避免切片扩容时复制非零 Builder 触发 panic。
type ToolCallAcc struct {
	ID        string
	Name      string
	Arguments string
}
