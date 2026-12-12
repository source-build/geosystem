package adminreq

type TestAIConfigRequest struct {
	Provider  string `form:"provider" json:"provider" validate:"required,oneof=openai anthropic ollama openrouter"`
	APIKey    string `form:"api_key" json:"api_key" validate:"required_unless=Provider ollama"`
	BaseURL   string `form:"base_url" json:"base_url" validate:"required,http_url"`
	Model     string `form:"model" json:"model" validate:"required"`
	MaxTokens int    `form:"max_tokens" json:"max_tokens" validate:"gte=0"`
}
