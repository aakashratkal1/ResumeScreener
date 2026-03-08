package providers

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestMultiProvider_FallsBackOnUnavailable verifies that when the primary
// provider is unavailable, the caller can wrap it with retry logic and
// ultimately surfaces the error after exhausting attempts.
//
// Note: actual provider fallback/selection lives in orchestrator.go
// (NewFromConfig). This file tests the retry + error-type behaviour across
// the provider layer.
func TestMultiProvider_RetryExhausted_ReturnsLastError(t *testing.T) {
	calls := 0
	p := &callCountProvider{fn: func() (*EvaluationResult, error) {
		calls++
		return nil, &ErrProviderUnavailable{Provider: "mock", Cause: errors.New("down")}
	}}
	_, err := evaluateWithRetry(context.Background(), p, "resume", "req",
		retryConfig{maxAttempts: 3, baseDelay: time.Millisecond})
	if err == nil {
		t.Fatal("expected error after exhausting retries")
	}
	if calls != 3 {
		t.Errorf("calls = %d, want 3", calls)
	}
}

// TestMultiProvider_AuthErrorNotRetried ensures auth errors immediately stop
// the retry loop without further provider calls.
func TestMultiProvider_AuthErrorNotRetried(t *testing.T) {
	calls := 0
	p := &callCountProvider{fn: func() (*EvaluationResult, error) {
		calls++
		return nil, &ErrAuth{Provider: "mock", Cause: errors.New("401")}
	}}
	_, err := evaluateWithRetry(context.Background(), p, "", "",
		retryConfig{maxAttempts: 5, baseDelay: time.Millisecond})
	if err == nil {
		t.Fatal("expected error")
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1 (no retry on auth)", calls)
	}
}

// TestMultiProvider_InvalidResponseNotRetried ensures that schema-level
// validation failures are not retried (they indicate a prompt/model issue,
// not a transient network failure).
func TestMultiProvider_InvalidResponseNotRetried(t *testing.T) {
	calls := 0
	p := &callCountProvider{fn: func() (*EvaluationResult, error) {
		calls++
		return nil, &ErrInvalidResponse{Provider: "mock", Raw: "bad json", Reason: "no score"}
	}}
	_, err := evaluateWithRetry(context.Background(), p, "", "",
		retryConfig{maxAttempts: 5, baseDelay: time.Millisecond})
	if err == nil {
		t.Fatal("expected error")
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1 (no retry on invalid response)", calls)
	}
}

// TestMultiProvider_RateLimitRetriedThenSucceeds simulates a provider that
// rate-limits for two calls and succeeds on the third.
func TestMultiProvider_RateLimitRetriedThenSucceeds(t *testing.T) {
	calls := 0
	p := &callCountProvider{fn: func() (*EvaluationResult, error) {
		calls++
		if calls < 3 {
			return nil, &ErrRateLimit{Provider: "mock", Cause: errors.New("429")}
		}
		return &EvaluationResult{
			Score:     6,
			Summary:   "Candidate has relevant experience in the required domain and meets most technical requirements for the role.",
			Strengths: []string{"Go experience"},
			Gaps:      []string{"No Kubernetes"},
			Reasoning: "Third attempt succeeded after rate limit cleared.",
		}, nil
	}}
	res, err := evaluateWithRetry(context.Background(), p, "resume", "req",
		retryConfig{maxAttempts: 3, baseDelay: time.Millisecond})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Score != 6 {
		t.Errorf("Score = %d, want 6", res.Score)
	}
	if calls != 3 {
		t.Errorf("calls = %d, want 3", calls)
	}
}

// TestMultiProvider_MockProviderPassesValidation verifies that the
// MockProvider's default output contains all required fields.
func TestMultiProvider_MockProviderPassesValidation(t *testing.T) {
	mock := &MockProvider{ScoreOverride: 7}
	res, err := mock.Evaluate(context.Background(), "resume text here", "requirements text here")
	if err != nil {
		t.Fatalf("MockProvider.Evaluate: %v", err)
	}
	if res.Score < 1 || res.Score > 10 {
		t.Errorf("Score = %d, want 1–10", res.Score)
	}
	if len(res.Summary) < 50 {
		t.Errorf("Summary too short (%d chars)", len(res.Summary))
	}
	if len(res.Strengths) == 0 {
		t.Error("Strengths should not be empty")
	}
	if len(res.Gaps) == 0 {
		t.Error("Gaps should not be empty")
	}
	if res.Reasoning == "" {
		t.Error("Reasoning should not be empty")
	}
}

// TestMultiProvider_MockProvider_ShouldError verifies error injection works.
func TestMultiProvider_MockProvider_ShouldError(t *testing.T) {
	mock := &MockProvider{ShouldError: true, ErrorMessage: "simulated failure"}
	_, err := mock.Evaluate(context.Background(), "r", "q")
	if err == nil {
		t.Fatal("expected error from MockProvider with ShouldError=true")
	}
}

// TestMultiProvider_MockProvider_RecordsInputs verifies that the mock
// captures the resume and requirements text for assertion in tests.
func TestMultiProvider_MockProvider_RecordsInputs(t *testing.T) {
	mock := &MockProvider{ScoreOverride: 5}
	_, _ = mock.Evaluate(context.Background(), "my resume", "my requirements")
	if mock.LastResumeText != "my resume" {
		t.Errorf("LastResumeText = %q, want %q", mock.LastResumeText, "my resume")
	}
	if mock.LastRequirementsText != "my requirements" {
		t.Errorf("LastRequirementsText = %q, want %q", mock.LastRequirementsText, "my requirements")
	}
}

// TestMultiProvider_ErrorTypes verifies that sentinel error type assertions
// work correctly for all provider error types.
func TestMultiProvider_ErrorTypes(t *testing.T) {
	var (
		authErr     error = &ErrAuth{Provider: "p", Cause: errors.New("401")}
		rateErr     error = &ErrRateLimit{Provider: "p", Cause: errors.New("429")}
		unavailErr  error = &ErrProviderUnavailable{Provider: "p", Cause: errors.New("503")}
		invalidErr  error = &ErrInvalidResponse{Provider: "p", Raw: "{}", Reason: "no score"}
	)

	var ae *ErrAuth
	if !errors.As(authErr, &ae) {
		t.Error("expected ErrAuth")
	}
	var re *ErrRateLimit
	if !errors.As(rateErr, &re) {
		t.Error("expected ErrRateLimit")
	}
	var ue *ErrProviderUnavailable
	if !errors.As(unavailErr, &ue) {
		t.Error("expected ErrProviderUnavailable")
	}
	var ie *ErrInvalidResponse
	if !errors.As(invalidErr, &ie) {
		t.Error("expected ErrInvalidResponse")
	}

	// isNonRetryable should recognise auth and invalid-response errors.
	if !isNonRetryable(authErr) {
		t.Error("ErrAuth should be non-retryable")
	}
	if !isNonRetryable(invalidErr) {
		t.Error("ErrInvalidResponse should be non-retryable")
	}
	if isNonRetryable(rateErr) {
		t.Error("ErrRateLimit should be retryable")
	}
	if isNonRetryable(unavailErr) {
		t.Error("ErrProviderUnavailable should be retryable")
	}
}
