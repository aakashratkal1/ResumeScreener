package providers

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// AnthropicProvider calls the Anthropic Messages API.
type AnthropicProvider struct {
	client anthropic.Client
	model  string
}

// NewAnthropicProvider creates an Anthropic provider using the given API key.
// If model is empty it defaults to claude-sonnet-4-6.
func NewAnthropicProvider(apiKey, model string) *AnthropicProvider {
	if model == "" {
		model = "claude-sonnet-4-6"
	}
	return &AnthropicProvider{
		client: anthropic.NewClient(option.WithAPIKey(apiKey)),
		model:  model,
	}
}

func (p *AnthropicProvider) Name() string { return "anthropic" }

func (p *AnthropicProvider) Evaluate(ctx context.Context, resumeText, requirementsText string) (*EvaluationResult, error) {
	prompt := assemblePrompt(resumeText, requirementsText)

	resp, err := p.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(p.model),
		MaxTokens: 2048,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return nil, mapAnthropicError(p.Name(), err)
	}

	if len(resp.Content) == 0 {
		return nil, &ErrInvalidResponse{Provider: p.Name(), Reason: "empty content in response"}
	}

	raw := strings.TrimSpace(resp.Content[0].Text)
	return parseEvaluationResponse(p.Name(), raw)
}

func mapAnthropicError(provider string, err error) error {
	msg := err.Error()
	if strings.Contains(msg, "401") || strings.Contains(msg, "authentication") {
		return &ErrAuth{Provider: provider, Cause: err}
	}
	if strings.Contains(msg, "429") || strings.Contains(msg, "rate_limit") || strings.Contains(msg, "overloaded") {
		return &ErrRateLimit{Provider: provider, Cause: err}
	}
	return fmt.Errorf("anthropic error: %w", err)
}
