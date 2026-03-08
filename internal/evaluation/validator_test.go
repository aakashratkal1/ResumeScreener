package evaluation

import (
	"testing"

	"github.com/aakash/resume-screener/internal/providers"
)

func validResult() *providers.EvaluationResult {
	return &providers.EvaluationResult{
		Score:     7,
		Summary:   "This candidate has strong experience in Go and distributed systems with ten years working at top tech companies and leading large engineering teams.",
		Strengths: []string{"Go expert", "strong leadership"},
		Gaps:      []string{"no Kubernetes"},
		Reasoning: "Detailed reasoning that matches requirements against resume content.",
	}
}

func TestValidateResult_Valid(t *testing.T) {
	if err := ValidateResult(validResult()); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateResult_ScoreOutOfRange(t *testing.T) {
	r := validResult()
	r.Score = 0
	if err := ValidateResult(r); err == nil {
		t.Error("expected error for score 0")
	}
	r.Score = 11
	if err := ValidateResult(r); err == nil {
		t.Error("expected error for score 11")
	}
}

func TestValidateResult_ShortSummary(t *testing.T) {
	r := validResult()
	r.Summary = "too short"
	if err := ValidateResult(r); err == nil {
		t.Error("expected error for short summary")
	}
}

func TestValidateResult_EmptyStrengths(t *testing.T) {
	r := validResult()
	r.Strengths = nil
	if err := ValidateResult(r); err == nil {
		t.Error("expected error for empty strengths")
	}
}

func TestValidateResult_EmptyGaps(t *testing.T) {
	r := validResult()
	r.Gaps = nil
	if err := ValidateResult(r); err == nil {
		t.Error("expected error for empty gaps")
	}
}

func TestValidateResult_EmptyReasoning(t *testing.T) {
	r := validResult()
	r.Reasoning = ""
	if err := ValidateResult(r); err == nil {
		t.Error("expected error for empty reasoning")
	}
}
