package model

type RepContent struct {
	IsTool   bool     `json:"is_tool"`
	ToolName string   `json:"tool_name"`
	Args     []string `json:"args"`
	Reply    string   `json:"reply"`
}

// GetWeather tool_name: get_weather desc = "获取对应城市天气，不需要传入市，只需要名字" args="城市名"
func GetWeather(city string) (weatherContent string) {
	if city == "茂名" {
		return "天气 暴雨 气温 10 摄氏度"
	}

	return "天气 炎热 气温 30 摄氏度"
}
