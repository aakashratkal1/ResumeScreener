package providers

import (
	"context"
	"errors"
)

// MockProvider is a test double for the Provider interface.
type MockProvider struct {
	ScoreOverride int
	ShouldError   bool
	ErrorMessage  string
	// LastResumeText and LastRequirementsText let tests inspect what was passed.
	LastResumeText       string
	LastRequirementsText string
}

func (m *MockProvider) Name() string { return "mock" }

func (m *MockProvider) Evaluate(_ context.Context, resumeText, requirementsText string) (*EvaluationResult, error) {
	m.LastResumeText = resumeText
	m.LastRequirementsText = requirementsText

	if m.ShouldError {
		msg := m.ErrorMessage
		if msg == "" {
			msg = "mock error"
		}
		return nil, errors.New(msg)
	}

	score := m.ScoreOverride
	if score == 0 {
		score = 7
	}

	return &EvaluationResult{
		Score:     score,
		Summary:   "Mock summary of the candidate with enough content to pass the minimum length validation for testing purposes.",
		Strengths: []string{"mock strength 1", "mock strength 2"},
		Gaps:      []string{"mock gap 1"},
		Reasoning: "Mock reasoning that references the resume and requirements in sufficient detail.",
	}, nil
}
