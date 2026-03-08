package providers

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestEvaluateWithRetry_SuccessFirstAttempt(t *testing.T) {
	mock := &MockProvider{ScoreOverride: 8}
	res, err := EvaluateWithRetry(context.Background(), mock, "resume", "requirements")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Score != 8 {
		t.Errorf("Score = %d, want 8", res.Score)
	}
}

func TestEvaluateWithRetry_NonRetryableAuthError(t *testing.T) {
	call := 0
	p := &callCountProvider{
		fn: func() (*EvaluationResult, error) {
			call++
			return nil, &ErrAuth{Provider: "test", Cause: errors.New("unauthorized")}
		},
	}
	_, err := evaluateWithRetry(context.Background(), p, "", "", retryConfig{maxAttempts: 3, baseDelay: time.Millisecond})
	if err == nil {
		t.Fatal("expected error")
	}
	if call != 1 {
		t.Errorf("expected 1 call (no retry on auth error), got %d", call)
	}
}

func TestEvaluateWithRetry_RetriableError(t *testing.T) {
	call := 0
	p := &callCountProvider{
		fn: func() (*EvaluationResult, error) {
			call++
			if call < 3 {
				return nil, &ErrRateLimit{Provider: "test", Cause: errors.New("429")}
			}
			return &EvaluationResult{
				Score:     5,
				Summary:   "A reasonably detailed summary of the candidate's background for testing retry behaviour of the provider wrapper.",
				Strengths: []string{"one"},
				Gaps:      []string{"two"},
				Reasoning: "Retry test reasoning.",
			}, nil
		},
	}
	res, err := evaluateWithRetry(context.Background(), p, "", "", retryConfig{maxAttempts: 3, baseDelay: time.Millisecond})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Score != 5 {
		t.Errorf("Score = %d, want 5", res.Score)
	}
	if call != 3 {
		t.Errorf("expected 3 calls, got %d", call)
	}
}

func TestEvaluateWithRetry_ExhaustsRetries(t *testing.T) {
	call := 0
	p := &callCountProvider{
		fn: func() (*EvaluationResult, error) {
			call++
			return nil, &ErrRateLimit{Provider: "test", Cause: errors.New("429")}
		},
	}
	_, err := evaluateWithRetry(context.Background(), p, "", "", retryConfig{maxAttempts: 3, baseDelay: time.Millisecond})
	if err == nil {
		t.Fatal("expected error after exhausting retries")
	}
	if call != 3 {
		t.Errorf("expected 3 calls, got %d", call)
	}
}

// callCountProvider is a test Provider where Evaluate calls fn().
type callCountProvider struct {
	fn func() (*EvaluationResult, error)
}

func (p *callCountProvider) Name() string { return "test" }
func (p *callCountProvider) Evaluate(_ context.Context, _, _ string) (*EvaluationResult, error) {
	return p.fn()
}
