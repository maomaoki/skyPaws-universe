package react

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/dblokhin/sse"
	model2 "github.com/maomaoki/skyPaws-universe/core/study/llm/ReAct/model"
)

func ReActStreamV2(baseURL, apiKey, modelName, prompt string) {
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

	// 3. ReAct （流式）
	sendMsgStreamV1(u, client, apiKey, modelName, messages)

}

// 发送 消息 并且 拿到 原始数据
func sendMsgStreamV2(
	url *url.URL,
	client *http.Client,
	apiKey string,
	modelName string,
	messages []model2.Message) {
	// 1. 构建 请求体
	payload, err := json.Marshal(model2.ChatRequest{
		Model:    modelName,
		Messages: messages,
		Stream:   true,
	})
	if err != nil {
		fmt.Println("创建请求体错误:", err.Error())
		return
	}

	// 2. 创建http请求
	req, _ := http.NewRequest(
		http.MethodPost,
		url.String(),
		bytes.NewBuffer(payload),
	)

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	// 3. 发送 请求
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	printSseV2(resp.Body)
}

func printSseV2(body io.ReadCloser) {
	defer func(body io.ReadCloser) {
		err := body.Close()
		if err != nil {

		}
	}(body)

	var full strings.Builder

	for event, err := range sse.Read(body) {
		if err != nil {
			fmt.Println("SSE 读取错误:", err)
			return
		}

		// event.Data 就是原来 eventData 里累积的原始 JSON
		raw := string(event.Data)
		if raw == "[DONE]" {
			return
		}

		var chunk model2.Chunk
		if err := json.Unmarshal(event.Data, &chunk); err != nil {
			fmt.Println("解析 chunk 失败:", err)
			continue
		}

		if len(chunk.Choices) > 0 {
			c := chunk.Choices[0]
			if c.Delta.Content != "" {
				full.WriteString(c.Delta.Content)
				fmt.Print(c.Delta.Content)
			}
			if c.FinishReason != nil && *c.FinishReason == "stop" {
				fmt.Println("\n--- 完整回复 ---")
				fmt.Println(full.String())
			}
		}
	}
}
