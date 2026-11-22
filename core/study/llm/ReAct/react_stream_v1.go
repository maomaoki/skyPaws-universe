package react

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	model2 "github.com/maomaoki/skyPaws-universe/core/study/llm/ReAct/model"
)

func ReActStreamV1(baseURL, apiKey, modelName, prompt string) {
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
func sendMsgStreamV1(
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

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
		}
	}(resp.Body)

	printSse(resp.Body)
}

func printSse(body io.ReadCloser) {
	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	var eventData strings.Builder
	var full strings.Builder

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			if eventData.Len() > 0 {
				raw := eventData.String()
				eventData.Reset()

				var chunk model2.Chunk
				if err := json.Unmarshal([]byte(raw), &chunk); err != nil {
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
				if chunk.Usage != nil {
					fmt.Printf("usage: prompt=%d completion=%d total=%d\n",
						chunk.Usage.PromptTokens,
						chunk.Usage.CompletionTokens,
						chunk.Usage.TotalTokens)
				}
			}
			continue // ← 放在 if 内部
		}

		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				return
			}
			if eventData.Len() > 0 {
				eventData.WriteString("\n")
			}
			eventData.WriteString(data)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("读取流出错:", err)
	}
}
