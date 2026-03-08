package providers

import (
	"context"
	"fmt"
)

// EvaluationResult is the standardised output from any LLM provider.
// All providers must populate every field.
type EvaluationResult struct {
	Position  string   `json:"position"`
	Score     int      `json:"score"`    // 1–10
	Summary   string   `json:"summary"`  // 5-10 sentence candidate overview
	Strengths []string `json:"strengths"`
	Gaps      []string `json:"gaps"`
	Reasoning string   `json:"reasoning"`
}

// Provider is the interface every LLM backend must implement.
type Provider interface {
	// Evaluate scores a candidate resume against position requirements.
	// resumeText is extracted plain text; requirementsText is the markdown
	// content of the position's requirements.md.
	Evaluate(ctx context.Context, resumeText, requirementsText string) (*EvaluationResult, error)

	// Name returns a short identifier for logging (e.g. "claude-code").
	Name() string
}

// ---- typed error hierarchy --------------------------------------------------

// ErrProviderUnavailable wraps errors where the provider itself cannot be reached
// (CLI not installed, network failure, etc.)
type ErrProviderUnavailable struct {
	Provider string
	Cause    error
}

func (e *ErrProviderUnavailable) Error() string {
	return fmt.Sprintf("provider %q unavailable: %v", e.Provider, e.Cause)
}
func (e *ErrProviderUnavailable) Unwrap() error { return e.Cause }

// ErrAuth wraps authentication / API-key errors.
type ErrAuth struct {
	Provider string
	Cause    error
}

func (e *ErrAuth) Error() string {
	return fmt.Sprintf("provider %q authentication error: %v", e.Provider, e.Cause)
}
func (e *ErrAuth) Unwrap() error { return e.Cause }

// ErrRateLimit wraps HTTP 429 / quota-exceeded responses.
type ErrRateLimit struct {
	Provider string
	Cause    error
}

func (e *ErrRateLimit) Error() string {
	return fmt.Sprintf("provider %q rate limit exceeded: %v", e.Provider, e.Cause)
}
func (e *ErrRateLimit) Unwrap() error { return e.Cause }

// ErrInvalidResponse is returned when the LLM output cannot be parsed or
// fails schema validation.
type ErrInvalidResponse struct {
	Provider string
	Reason   string
	Raw      string
}

func (e *ErrInvalidResponse) Error() string {
	return fmt.Sprintf("provider %q returned invalid response: %s", e.Provider, e.Reason)
}
