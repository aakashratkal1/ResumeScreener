package providers

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

// GeminiProvider calls the Google Gemini API.
type GeminiProvider struct {
	apiKey string
	model  string
}

// NewGeminiProvider creates a Gemini provider using the given API key.
// If model is empty it defaults to gemini-2.0-flash.
func NewGeminiProvider(apiKey, model string) *GeminiProvider {
	if model == "" {
		model = "gemini-3-flash-preview"
	}
	return &GeminiProvider{apiKey: apiKey, model: model}
}

func (p *GeminiProvider) Name() string { return "gemini" }

func (p *GeminiProvider) Evaluate(ctx context.Context, resumeText, requirementsText string) (*EvaluationResult, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  p.apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, &ErrProviderUnavailable{Provider: p.Name(), Cause: err}
	}

	prompt := assemblePrompt(resumeText, requirementsText)

	result, err := client.Models.GenerateContent(ctx, p.model,
		genai.Text(prompt),
		nil,
	)
	if err != nil {
		return nil, mapGeminiError(p.Name(), err)
	}

	raw := strings.TrimSpace(result.Text())
	evalResult, err := parseEvaluationResponse(p.Name(), raw)
	if err != nil {
		return nil, err
	}
	return evalResult, nil
}

func mapGeminiError(provider string, err error) error {
	msg := err.Error()
	if strings.Contains(msg, "401") || strings.Contains(msg, "API_KEY_INVALID") || strings.Contains(msg, "UNAUTHENTICATED") {
		return &ErrAuth{Provider: provider, Cause: err}
	}
	if strings.Contains(msg, "429") || strings.Contains(msg, "RESOURCE_EXHAUSTED") {
		return &ErrRateLimit{Provider: provider, Cause: err}
	}
	return fmt.Errorf("gemini error: %w", err)
}
