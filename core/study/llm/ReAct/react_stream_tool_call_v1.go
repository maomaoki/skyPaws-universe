package react

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/dblokhin/sse"
	model2 "github.com/maomaoki/skyPaws-universe/core/study/llm/ReAct/model"
)

func ReActStreamToolCallV1(baseURL, apiKey, modelName, prompt string) {
	// 1. 构建 url
	u, _ := url.Parse(baseURL)
	u.Path = u.Path + "/chat/completions"

	// 2. 构建 client
	client := &http.Client{}

	// 3. 构建 消息列表
	var messages []model2.Message
	messages = append(messages, model2.Message{
		Role:    model2.RoleSystem,
		Content: "你叫贾维斯！是一位无敌ai管家。平时称呼我为 “老大” 。"})
	messages = append(messages, model2.Message{
		Role:    model2.RoleUser,
		Content: prompt,
	})

	// 4. ReAct 循环（流式）
	runStreamToolCallV1(u, client, apiKey, modelName, messages, weatherTools())
}

// runStreamToolCallV1 流式请求 → 拿工具调用 → 执行工具 → 把结果回传 → 再请求，直到模型给出最终回答。
func runStreamToolCallV1(
	url *url.URL,
	client *http.Client,
	apiKey string,
	modelName string,
	messages []model2.Message,
	tools []model2.Tool) {

	// 循环上限，防止模型反复发起工具调用停不下来
	for step := 1; step <= maxSteps; step++ {

		toolCalls, err := sendMsgStreamToolCallV1(url, client, apiKey, modelName, messages, tools)
		if err != nil {
			fmt.Println("请求失败:", err)
			return
		}

		// 没有工具调用：说明模型本轮已经直接给出回答，流程结束
		if len(toolCalls) == 0 {
			return
		}

		// 1. 先把模型发起调用的这条 assistant 消息原样回填，
		//    否则下一轮模型看不到自己调过什么，工具结果也对不上 id
		messages = append(messages, model2.Message{
			Role:      model2.RoleAssistant,
			ToolCalls: toMessageToolCalls(toolCalls),
		})

		// 2. 逐个执行工具，把结果作为 role=tool 的消息追加
		fmt.Println("\n--- 工具调用 ---")
		for _, tc := range toolCalls {
			result := callLocalFunction(tc.Name, tc.Arguments)
			fmt.Printf("%s(%s) => %s\n", tc.Name, tc.Arguments, result)

			messages = append(messages, model2.Message{
				Role:       model2.RoleTool,
				ToolCallID: tc.ID, // 模型返回的原 id，不能改
				Content:    result,
			})
		}
	}

	fmt.Println("循环次数已到达上限，请检查服务!")
}

// sendMsgStreamToolCallV1 发起一次流式请求，打印文本增量，返回累积完成的工具调用。
func sendMsgStreamToolCallV1(
	url *url.URL,
	client *http.Client,
	apiKey string,
	modelName string,
	messages []model2.Message,
	tools []model2.Tool) ([]model2.ToolCallAcc, error) {

	// 1. 构建 请求体
	payload, err := json.Marshal(model2.ChatRequest{
		Model:    modelName,
		Messages: messages,
		Stream:   true,
		Tools:    tools,
	})
	if err != nil {
		return nil, fmt.Errorf("创建请求体错误: %w", err)
	}

	// 2. 创建http请求
	req, err := http.NewRequest(
		http.MethodPost,
		url.String(),
		bytes.NewBuffer(payload),
	)
	if err != nil {
		return nil, fmt.Errorf("创建请求错误: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	// 3. 发送 请求
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("服务返回 %d: %s", resp.StatusCode, string(body))
	}

	// 4. 解析 SSE
	return printSseToolCallV1(resp.Body)
}

// printSseToolCallV1 读取 SSE 流：文本增量实时打印，工具调用按 index 累积分片。
func printSseToolCallV1(body io.Reader) ([]model2.ToolCallAcc, error) {
	var toolCalls []model2.ToolCallAcc

	for event, err := range sse.Read(body) {
		if err != nil {
			return nil, fmt.Errorf("SSE 读取错误: %w", err)
		}

		// event.Data 是同一事件里多条 data: 行拼起来的原始 JSON
		if string(event.Data) == "[DONE]" {
			break
		}

		var chunk model2.Chunk
		if err := json.Unmarshal(event.Data, &chunk); err != nil {
			fmt.Println("解析 chunk 失败:", err)
			continue
		}

		if len(chunk.Choices) == 0 {
			continue
		}
		c := chunk.Choices[0]

		// 1. 普通文本增量：实时输出
		if c.Delta.Content != "" {
			fmt.Print(c.Delta.Content)
		}

		// 2. 工具调用增量：按 index 累积分片
		for _, tc := range c.Delta.ToolCalls {
			for len(toolCalls) <= tc.Index {
				toolCalls = append(toolCalls, model2.ToolCallAcc{})
			}
			acc := &toolCalls[tc.Index]
			if tc.ID != "" {
				acc.ID = tc.ID
			}
			if tc.Function.Name != "" {
				acc.Name = tc.Function.Name
			}
			acc.Arguments += tc.Function.Arguments
		}

		// 3. finish_reason=stop 表示本轮文本说完，换个行避免和下一轮输出粘连
		if c.FinishReason != nil && *c.FinishReason == stop {
			fmt.Println()
		}
	}

	return toolCalls, nil
}

// toMessageToolCalls 把累积结果转成可回填进请求历史的 tool_calls 结构。
func toMessageToolCalls(toolCalls []model2.ToolCallAcc) []model2.MessageToolCall {
	out := make([]model2.MessageToolCall, 0, len(toolCalls))
	for _, tc := range toolCalls {
		out = append(out, model2.MessageToolCall{
			ID:   tc.ID,
			Type: "function",
			Function: model2.MessageFunction{
				Name:      tc.Name,
				Arguments: tc.Arguments,
			},
		})
	}
	return out
}

// weatherTools 本轮对话可供模型调用的工具清单。
func weatherTools() []model2.Tool {
	return []model2.Tool{
		{
			Type: "function",
			Function: model2.FunctionDef{
				Name:        "get_weather",
				Description: "获取对应城市天气，不需要传入市，只需要名字",
				Parameters: model2.Parameters{
					Type: "object",
					Properties: map[string]model2.Property{
						"location": {
							Type:        "string",
							Description: "城市名，例如 茂名",
						},
					},
					Required: []string{"location"},
				},
			},
		},
	}
}

// callLocalFunction 按函数名分发到本地实现，返回给模型的工具结果字符串。
func callLocalFunction(name, argsJSON string) string {
	switch name {
	case "get_weather":
		var args struct {
			Location string `json:"location"`
		}
		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return `{"error":"参数解析失败: ` + err.Error() + `"}`
		}

		return model2.GetWeather(args.Location)

	default:
		return `{"error":"未知函数: ` + name + `"}`
	}
}
