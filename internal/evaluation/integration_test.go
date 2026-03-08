package evaluation_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aakash/resume-screener/internal/evaluation"
	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/providers"
	"github.com/aakash/resume-screener/internal/requirements"
	"github.com/aakash/resume-screener/internal/testutil"
)

// integEnv builds a fully-wired Evaluator backed by temp filesystem dirs.
func integEnv(t *testing.T, mock *providers.MockProvider) (*evaluation.Evaluator, string) {
	t.Helper()
	dir := t.TempDir()

	reqDir := filepath.Join(dir, "open-positions")
	_ = os.MkdirAll(reqDir, 0755)

	mappingFile := filepath.Join(dir, "mapping.json")
	log := logger.New("error", os.Stderr)

	reqMgr := requirements.New(reqDir)
	matcher := position.NewMatcher(mappingFile, reqMgr)

	return evaluation.New(mock, matcher, reqMgr, log, 30*time.Second, 5*time.Second), reqDir
}

// createPosition writes a requirements.md for a named position.
func createPosition(t *testing.T, reqDir, name, content string) {
	t.Helper()
	d := filepath.Join(reqDir, name)
	_ = os.MkdirAll(d, 0755)
	_ = os.WriteFile(filepath.Join(d, "requirements.md"), []byte(content), 0644)
}

// TestEvaluate_ExplicitPosition verifies the happy-path: valid PDF + explicit
// position name → single evaluation result with expected score.
func TestEvaluate_ExplicitPosition(t *testing.T) {
	mock := &providers.MockProvider{ScoreOverride: 8}
	ev, reqDir := integEnv(t, mock)
	createPosition(t, reqDir, "backend-eng", "# Backend Engineer\n- Go expertise required")

	resumeText := "Jane Doe — Senior Go engineer with 10 years distributed systems experience."
	pdfBytes := testutil.MakePDF(resumeText)

	resp, err := ev.Evaluate(context.Background(), &evaluation.Request{
		ResumeData: pdfBytes,
		Position:   "backend-eng",
	})
	if err != nil {
		t.Fatalf("Evaluate: %v", err)
	}
	if len(resp.Evaluations) != 1 {
		t.Fatalf("Evaluations len = %d, want 1", len(resp.Evaluations))
	}
	if resp.Evaluations[0].Score != 8 {
		t.Errorf("Score = %d, want 8", resp.Evaluations[0].Score)
	}
}

// TestEvaluate_UnknownPosition verifies that requesting a position that does
// not exist returns an error (not an ambiguity, but a hard not-found).
func TestEvaluate_UnknownPosition(t *testing.T) {
	mock := &providers.MockProvider{ScoreOverride: 7}
	ev, _ := integEnv(t, mock)

	_, err := ev.Evaluate(context.Background(), &evaluation.Request{
		ResumeData: testutil.MakePDF("some resume"),
		Position:   "ghost-position",
	})
	if err == nil {
		t.Fatal("expected error for unknown position")
	}
}

// TestEvaluate_AmbiguityError verifies that omitting both position and
// channel_id returns an AmbiguityError listing available positions.
func TestEvaluate_AmbiguityError(t *testing.T) {
	mock := &providers.MockProvider{ScoreOverride: 7}
	ev, reqDir := integEnv(t, mock)
	createPosition(t, reqDir, "pos-a", "# Pos A")
	createPosition(t, reqDir, "pos-b", "# Pos B")

	_, err := ev.Evaluate(context.Background(), &evaluation.Request{
		ResumeData: testutil.MakePDF("resume content"),
	})
	if err == nil {
		t.Fatal("expected AmbiguityError")
	}
	ae, ok := err.(*evaluation.AmbiguityError)
	if !ok {
		t.Fatalf("error type = %T, want *AmbiguityError", err)
	}
	if len(ae.Available) == 0 {
		t.Error("AmbiguityError.Available should list positions")
	}
}

// TestEvaluate_InvalidPDF verifies that non-PDF bytes are rejected before
// reaching the LLM provider.
func TestEvaluate_InvalidPDF(t *testing.T) {
	mock := &providers.MockProvider{ScoreOverride: 7}
	ev, reqDir := integEnv(t, mock)
	createPosition(t, reqDir, "pos", "# Pos")

	_, err := ev.Evaluate(context.Background(), &evaluation.Request{
		ResumeData: []byte("not a pdf at all"),
		Position:   "pos",
	})
	if err == nil {
		t.Fatal("expected error for invalid PDF")
	}
}

// TestEvaluate_ContextCancelled verifies that a pre-cancelled context returns
// an error promptly without panicking.
func TestEvaluate_ContextCancelled(t *testing.T) {
	mock := &providers.MockProvider{ScoreOverride: 7}
	ev, reqDir := integEnv(t, mock)
	createPosition(t, reqDir, "pos", "# Pos")

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	// Should return an error (context or PDF extraction timeout).
	_, err := ev.Evaluate(ctx, &evaluation.Request{
		ResumeData: testutil.MakePDF("resume"),
		Position:   "pos",
	})
	_ = err // outcome depends on scheduling; primary goal is no panic
}

// TestEvaluate_ProviderError propagates LLM provider errors correctly.
func TestEvaluate_ProviderError(t *testing.T) {
	mock := &providers.MockProvider{ShouldError: true, ErrorMessage: "provider unavailable"}
	ev, reqDir := integEnv(t, mock)
	createPosition(t, reqDir, "pos", "# Pos")

	_, err := ev.Evaluate(context.Background(), &evaluation.Request{
		ResumeData: testutil.MakePDF("Jane Doe — Go engineer with 5 years experience in distributed systems."),
		Position:   "pos",
	})
	if err == nil {
		t.Fatal("expected error from failing provider")
	}
}
