package providers

import (
	"context"
	"fmt"
	"strings"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
)

// OpenAIProvider calls the OpenAI Chat Completions API.
type OpenAIProvider struct {
	client openai.Client
	model  string
}

// NewOpenAIProvider creates an OpenAI provider using the given API key.
// If model is empty it defaults to gpt-4o.
func NewOpenAIProvider(apiKey, model string) *OpenAIProvider {
	if model == "" {
		model = "gpt-4o"
	}
	return &OpenAIProvider{
		client: openai.NewClient(option.WithAPIKey(apiKey)),
		model:  model,
	}
}

func (p *OpenAIProvider) Name() string { return "openai" }

func (p *OpenAIProvider) Evaluate(ctx context.Context, resumeText, requirementsText string) (*EvaluationResult, error) {
	prompt := assemblePrompt(resumeText, requirementsText)

	resp, err := p.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: openai.ChatModel(p.model),
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
	})
	if err != nil {
		return nil, mapOpenAIError(p.Name(), err)
	}

	if len(resp.Choices) == 0 {
		return nil, &ErrInvalidResponse{Provider: p.Name(), Reason: "no choices in response"}
	}

	raw := strings.TrimSpace(resp.Choices[0].Message.Content)
	return parseEvaluationResponse(p.Name(), raw)
}

func mapOpenAIError(provider string, err error) error {
	msg := err.Error()
	if strings.Contains(msg, "401") || strings.Contains(msg, "Unauthorized") || strings.Contains(msg, "invalid_api_key") {
		return &ErrAuth{Provider: provider, Cause: err}
	}
	if strings.Contains(msg, "429") || strings.Contains(msg, "rate_limit") {
		return &ErrRateLimit{Provider: provider, Cause: err}
	}
	return fmt.Errorf("openai error: %w", err)
}
