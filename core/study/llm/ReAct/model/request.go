// Package model 存放 /chat/completions 的请求体、响应体结构和消息角色常量。
package model

// Message 一条对话消息，对应请求体 messages 数组的元素。
type Message struct {
	// Role 角色，取值见 role.go 中的常量
	Role Role `json:"role"`
	// Content 正文；assistant 只发起工具调用时可以为空
	Content string `json:"content,omitempty"`
	// ToolCallID 仅 role=tool 时使用：本次结果对应哪次工具调用
	ToolCallID string `json:"tool_call_id,omitempty"`
	// ToolCalls assistant 消息里模型发起的工具调用；回传历史时必须原样带回
	ToolCalls []MessageToolCall `json:"tool_calls,omitempty"`
}

// MessageToolCall messages[].tool_calls 的元素，用于把模型发起过的调用回填进历史。
type MessageToolCall struct {
	// ID 工具调用 ID，tool 消息用它对应回哪次调用
	ID string `json:"id"`
	// Type 调用类型，目前固定为 "function"
	Type string `json:"type"`
	// Function 调用的函数名与参数
	Function MessageFunction `json:"function"`
}

// MessageFunction 工具调用的函数信息。
type MessageFunction struct {
	// Name 要调用的函数名
	Name string `json:"name"`
	// Arguments 函数参数，JSON 字符串（注意是字符串，不是对象）
	Arguments string `json:"arguments"`
}

// ChatRequest /chat/completions 的请求体（只声明循环用到的字段）。
type ChatRequest struct {
	// Model 模型名
	Model string `json:"model"`
	// Messages 对话历史，循环中不断追加
	Messages []Message `json:"messages"`
	// 是否流式输出
	Stream bool `json:"stream,omitempty"`
	// 工具列表
	Tools []Tool `json:"tools,omitempty"`
}

type Tool struct {
	// 工具类型，目前 OpenAI 兼容接口固定为 "function"
	Type string `json:"type"`
	// 函数的具体定义
	Function FunctionDef `json:"function"`
}

type FunctionDef struct {
	// 函数名，模型调用时返回这个名字
	Name string `json:"name"`
	// 给模型看的自然语言说明，决定它何时调用
	Description string `json:"description"`
	// JSON Schema，描述入参结构
	Parameters Parameters `json:"parameters"`
}

type Parameters struct {
	// 固定 "object"
	Type string `json:"type"`
	// 参数名 -> 参数定义
	Properties map[string]Property `json:"properties,omitempty"`

	Required []string `json:"required,omitempty"`
}

// Property 单个参数的定义，覆盖常见类型
type Property struct {
	// string/number/integer/boolean/array/object
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
	// 枚举约束（仅字符串场景常用）
	Enum []string `json:"enum,omitempty"`
	// type=array 时的元素 schema
	Items *Property `json:"items,omitempty"`
	// type=object 时的嵌套字段
	Properties map[string]Property `json:"properties,omitempty"`
	// 嵌套 object 的必填
	Required []string `json:"required,omitempty"`
}
