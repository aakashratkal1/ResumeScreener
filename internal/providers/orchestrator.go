package providers

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/aakash/resume-screener/internal/config"
)

// NewFromConfig instantiates the correct Provider from the application config.
func NewFromConfig(cfg *config.Config) (Provider, error) {
	switch cfg.LLMProvider {
	case "claude-code":
		p := NewClaudeCodeProvider(cfg.ClaudeCodeCLIPath)
		if err := p.Validate(); err != nil {
			return nil, err
		}
		return p, nil
	case "openai":
		if cfg.OpenAIAPIKey == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY must be set when LLM_PROVIDER=openai")
		}
		return NewOpenAIProvider(cfg.OpenAIAPIKey, ""), nil
	case "anthropic":
		if cfg.AnthropicAPIKey == "" {
			return nil, fmt.Errorf("ANTHROPIC_API_KEY must be set when LLM_PROVIDER=anthropic")
		}
		return NewAnthropicProvider(cfg.AnthropicAPIKey, ""), nil
	case "gemini":
		if cfg.GeminiAPIKey == "" {
			return nil, fmt.Errorf("GEMINI_API_KEY must be set when LLM_PROVIDER=gemini")
		}
		return NewGeminiProvider(cfg.GeminiAPIKey, ""), nil
	default:
		return nil, fmt.Errorf("unsupported LLM_PROVIDER %q", cfg.LLMProvider)
	}
}

// retryConfig controls the retry behaviour.
type retryConfig struct {
	maxAttempts int
	baseDelay   time.Duration
}

var defaultRetry = retryConfig{maxAttempts: 3, baseDelay: time.Second}

// EvaluateWithRetry wraps a Provider.Evaluate call with exponential backoff.
// It retries on ErrRateLimit and generic (non-auth, non-validation) errors.
// It does NOT retry on ErrAuth or ErrInvalidResponse (permanent failures).
func EvaluateWithRetry(ctx context.Context, p Provider, resumeText, requirementsText string) (*EvaluationResult, error) {
	return evaluateWithRetry(ctx, p, resumeText, requirementsText, defaultRetry)
}

func evaluateWithRetry(ctx context.Context, p Provider, resumeText, requirementsText string, rc retryConfig) (*EvaluationResult, error) {
	var lastErr error

	for attempt := 1; attempt <= rc.maxAttempts; attempt++ {
		result, err := p.Evaluate(ctx, resumeText, requirementsText)
		if err == nil {
			return result, nil
		}

		lastErr = err

		// Never retry permanent errors.
		if isNonRetryable(err) {
			return nil, err
		}

		// Stop if context is cancelled.
		if ctx.Err() != nil {
			return nil, fmt.Errorf("context cancelled after %d attempt(s): %w", attempt, ctx.Err())
		}

		if attempt < rc.maxAttempts {
			delay := backoffDelay(rc.baseDelay, attempt)
			select {
			case <-ctx.Done():
				return nil, fmt.Errorf("context cancelled during retry backoff: %w", ctx.Err())
			case <-time.After(delay):
			}
		}
	}

	return nil, fmt.Errorf("provider %q failed after %d attempts: %w", p.Name(), rc.maxAttempts, lastErr)
}

// isNonRetryable returns true for errors that should not be retried.
func isNonRetryable(err error) bool {
	var authErr *ErrAuth
	if errors.As(err, &authErr) {
		return true
	}
	var invalidErr *ErrInvalidResponse
	if errors.As(err, &invalidErr) {
		return true
	}
	return false
}

// backoffDelay returns exponential backoff: 1s, 2s, 4s, … capped at 30s.
func backoffDelay(base time.Duration, attempt int) time.Duration {
	d := base * time.Duration(math.Pow(2, float64(attempt-1)))
	if d > 30*time.Second {
		d = 30 * time.Second
	}
	return d
}
