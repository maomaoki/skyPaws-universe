package main

import (
	"github.com/maomaoki/skyPaws-universe/core/bootstrap"
	"github.com/maomaoki/skyPaws-universe/core/study/llm/ReAct"
)

func main() {

	err := bootstrap.Init("config.yaml")
	if err != nil {
		return
	}

	react.ReActStreamToolCallV1(
		bootstrap.ModelURL,
		bootstrap.ModelKey,
		bootstrap.ModelName,
		"你好,查一下广东茂名天气")

}
