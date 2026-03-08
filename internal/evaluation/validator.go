package evaluation

import (
	"fmt"
	"strings"

	"github.com/aakash/resume-screener/internal/providers"
)

// ValidateResult checks that an EvaluationResult from any provider meets the
// required schema before it is returned to the caller.
func ValidateResult(r *providers.EvaluationResult) error {
	var errs []string

	if r.Score < 1 || r.Score > 10 {
		errs = append(errs, fmt.Sprintf("score %d is outside valid range [1, 10]", r.Score))
	}

	summary := strings.TrimSpace(r.Summary)
	if len(summary) < 50 {
		errs = append(errs, fmt.Sprintf("summary too short (%d chars, minimum 50)", len(summary)))
	}
	if len(summary) > 2000 {
		errs = append(errs, fmt.Sprintf("summary too long (%d chars, maximum 2000)", len(summary)))
	}

	if len(r.Strengths) == 0 {
		errs = append(errs, "strengths array must not be empty")
	}

	if len(r.Gaps) == 0 {
		errs = append(errs, "gaps array must not be empty")
	}

	if strings.TrimSpace(r.Reasoning) == "" {
		errs = append(errs, "reasoning must not be empty")
	}

	if len(errs) > 0 {
		return fmt.Errorf("invalid LLM response: %s", strings.Join(errs, "; "))
	}
	return nil
}
