package react

type Model struct {
	apiUrl    string
	apiKey    string
	modelName string
}

type ChatOpenAi struct {
	model Model
}

func (c *ChatOpenAi) inv() {

}
