// Package react 实现 ReAct（Reasoning + Acting）循环对话。
package react

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	model2 "github.com/maomaoki/skyPaws-universe/core/study/llm/ReAct/model"
	"github.com/maomaoki/skyPaws-universe/core/study/llm/ReAct/prompts"
)

// ReActChat 用 ReAct 循环处理一条用户消息。
func ReActChatV1(baseURL, apiKey, modelName, prompt string) {

	// 次数
	step := 0

	// 1. 创建 HTTP 客户端，用于本轮所有请求
	client := &http.Client{}
	u, _ := url.Parse(baseURL)
	u.Path = u.Path + "/chat/completions"

	// 2. 创建 消息列表 用于 上下文
	var messages []model2.Message

	// 3. 先放进去 系统提示词
	messages = append(messages, model2.Message{
		Role:    model2.RoleSystem,
		Content: "你叫贾维斯！是一位无敌ai管家。平时称呼我为 “老大” 。"},
		model2.Message{
			Role:    model2.RoleSystem,
			Content: prompts.ToolsPrompt},
		model2.Message{Role: model2.RoleUser, Content: prompt})

	// 4. 循环
	for {

		step++
		response := sendMsgV1(
			u,
			client,
			apiKey,
			modelName,
			messages)

		fmt.Printf("第 %d 次 执行结果: %s \n", step, response.Choices[0].Message.Content)
		fmt.Println("--------------------------------------------------------------")

		var repContent model2.RepContent
		// 手动 解析 响应
		err := json.Unmarshal([]byte(response.Choices[0].Message.Content), &repContent)
		if err != nil {
			fmt.Println("解析错误")
			return
		}

		// 判断 是否 完成
		if repContent.IsTool == false {
			// 完成 直接 打印
			fmt.Println(repContent.Reply)
			return
		}

		// 拼接 一下 llm 需要 工具 的 历史消息
		messages = append(messages, model2.Message{
			Role:    model2.RoleAssistant,
			Content: repContent.Reply})

		// 调用 工具
		if repContent.ToolName == "get_weather" {
			weather := model2.GetWeather(repContent.Args[0])
			// 拼接 工具调用结果
			messages = append(messages, model2.Message{
				Role:    model2.RoleUser,
				Content: fmt.Sprintf("查询的天气为: %s", weather)})
		}

		if step >= maxSteps {
			fmt.Println("循环次数已到达上限，请检查服务!")
			return
		}

	}

}

// 发送 请求 然后 返回 响应字符串
func sendMsgV1(
	url *url.URL,
	client *http.Client,
	apiKey string,
	modelName string,
	messages []model2.Message) (chatResponse model2.ChatResponse) {

	// 1. 封装 请求体
	payload, _ := json.Marshal(model2.ChatRequest{
		Model:    modelName,
		Messages: messages,
	})

	// 2. 创建 HTTP 请求，写入头
	req, _ := http.NewRequest("POST", url.String(), bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	// 4. client 发出去，拿回响应
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		return
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)

	// 拿到原始数据
	println("---------------------------------------------------")
	println("原始数据:  " + string(body))
	println("---------------------------------------------------")

	// 返回
	err = json.Unmarshal(body, &chatResponse)
	if err != nil {
		fmt.Println(err)
		return
	}

	return chatResponse
}
