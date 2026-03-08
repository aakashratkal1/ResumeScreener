package slack

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/aakash/resume-screener/internal/providers"
)

// --- scoreColor ---

func TestScoreColor_Green(t *testing.T) {
	for _, score := range []int{7, 8, 9, 10} {
		if got := scoreColor(score); got != "#36a64f" {
			t.Errorf("scoreColor(%d) = %q, want #36a64f", score, got)
		}
	}
}

func TestScoreColor_Yellow(t *testing.T) {
	for _, score := range []int{5, 6} {
		if got := scoreColor(score); got != "#e8a838" {
			t.Errorf("scoreColor(%d) = %q, want #e8a838", score, got)
		}
	}
}

func TestScoreColor_Red(t *testing.T) {
	for _, score := range []int{1, 2, 3, 4} {
		if got := scoreColor(score); got != "#cc0000" {
			t.Errorf("scoreColor(%d) = %q, want #cc0000", score, got)
		}
	}
}

// --- scoreBand ---

func TestScoreBand(t *testing.T) {
	cases := []struct {
		score int
		want  string
	}{
		{10, "Exceptional"},
		{9, "Exceptional"},
		{8, "Strong"},
		{7, "Strong"},
		{6, "Partial match"},
		{5, "Partial match"},
		{4, "Weak"},
		{3, "Weak"},
		{2, "Poor"},
		{1, "Poor"},
	}
	for _, c := range cases {
		if got := scoreBand(c.score); got != c.want {
			t.Errorf("scoreBand(%d) = %q, want %q", c.score, got, c.want)
		}
	}
}

// --- truncate ---

func TestTruncate_ShortString(t *testing.T) {
	s := "hello"
	if got := truncate(s, 100); got != s {
		t.Errorf("truncate(%q, 100) = %q, want %q", s, got, s)
	}
}

func TestTruncate_ExactLength(t *testing.T) {
	s := "abcde"
	if got := truncate(s, 5); got != s {
		t.Errorf("truncate(%q, 5) = %q, want unchanged", s, got)
	}
}

func TestTruncate_LongString(t *testing.T) {
	s := strings.Repeat("a", 10)
	got := truncate(s, 5)
	if len([]rune(got)) != 5 {
		t.Errorf("truncate result len = %d, want 5", len([]rune(got)))
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("truncate result %q should end with ellipsis", got)
	}
}

// --- bulletList ---

func TestBulletList(t *testing.T) {
	items := []string{"Go", "Python"}
	got := bulletList(items)
	if !strings.Contains(got, "• Go") {
		t.Errorf("bulletList missing '• Go': %q", got)
	}
	if !strings.Contains(got, "• Python") {
		t.Errorf("bulletList missing '• Python': %q", got)
	}
}

func TestBulletList_Empty(t *testing.T) {
	got := bulletList(nil)
	if got != "" {
		t.Errorf("bulletList(nil) = %q, want empty", got)
	}
}

// --- FormatEvaluation ---

func sampleResult(score int) *providers.EvaluationResult {
	return &providers.EvaluationResult{
		Position:  "backend",
		Score:     score,
		Summary:   "Good candidate",
		Strengths: []string{"Go experience"},
		Gaps:      []string{"No Kubernetes"},
		Reasoning: "Strong systems background",
	}
}

func TestFormatEvaluation_ContainsPositionAndScore(t *testing.T) {
	blocks := FormatEvaluation(sampleResult(8))
	// Render blocks to a simple text join for assertions.
	text := blocksText(blocks)
	if !strings.Contains(text, "backend") {
		t.Error("FormatEvaluation: expected position name 'backend' in blocks")
	}
	if !strings.Contains(text, "8/10") {
		t.Error("FormatEvaluation: expected score '8/10' in blocks")
	}
}

func TestFormatEvaluation_ContainsSummary(t *testing.T) {
	blocks := FormatEvaluation(sampleResult(7))
	text := blocksText(blocks)
	if !strings.Contains(text, "good candidate") {
		t.Error("FormatEvaluation: expected summary text in blocks")
	}
}

func TestFormatEvaluation_NoStrengthsOrGaps(t *testing.T) {
	r := &providers.EvaluationResult{
		Position: "pm",
		Score:    5,
		Summary:  "Average",
	}
	blocks := FormatEvaluation(r)
	text := blocksText(blocks)
	if strings.Contains(text, "Strengths") {
		t.Error("FormatEvaluation: unexpected Strengths section when empty")
	}
	if strings.Contains(text, "Gaps") {
		t.Error("FormatEvaluation: unexpected Gaps section when empty")
	}
}

func TestFormatEvaluation_LowScoreHasPoorBand(t *testing.T) {
	blocks := FormatEvaluation(sampleResult(2))
	text := blocksText(blocks)
	if !strings.Contains(text, "poor") {
		t.Errorf("FormatEvaluation score=2: expected 'poor' band, got: %s", text)
	}
}

// --- FormatMultiEvaluation ---

func TestFormatMultiEvaluation_Empty(t *testing.T) {
	blocks := FormatMultiEvaluation(nil)
	text := blocksText(blocks)
	if !strings.Contains(text, "no evaluation results") {
		t.Errorf("FormatMultiEvaluation(nil): %q", text)
	}
}

func TestFormatMultiEvaluation_SingleResult(t *testing.T) {
	blocks := FormatMultiEvaluation([]*providers.EvaluationResult{sampleResult(7)})
	text := blocksText(blocks)
	if !strings.Contains(text, "backend") {
		t.Error("FormatMultiEvaluation single: expected position name")
	}
}

func TestFormatMultiEvaluation_SortedDescending(t *testing.T) {
	results := []*providers.EvaluationResult{
		{Position: "low", Score: 3, Summary: "weak"},
		{Position: "high", Score: 9, Summary: "excellent"},
	}
	blocks := FormatMultiEvaluation(results)
	text := blocksText(blocks)
	highIdx := strings.Index(text, "high")
	lowIdx := strings.Index(text, "low")
	if highIdx == -1 || lowIdx == -1 {
		t.Fatal("both positions should appear")
	}
	if highIdx > lowIdx {
		t.Error("expected higher-score position to appear before lower-score position")
	}
}

func TestFormatMultiEvaluation_ThreeResultsAllShown(t *testing.T) {
	results := []*providers.EvaluationResult{
		{Position: "backend", Score: 9, Summary: "top"},
		{Position: "devops", Score: 7, Summary: "good"},
		{Position: "pm", Score: 4, Summary: "weak"},
	}
	blocks := FormatMultiEvaluation(results)
	text := blocksText(blocks)
	for _, pos := range []string{"backend", "devops", "pm"} {
		if !strings.Contains(text, pos) {
			t.Errorf("expected position %q in blocks", pos)
		}
	}
	if strings.Contains(text, "see all") {
		t.Error("should not contain 'see all' button")
	}
}

// --- FormatMultiSummary ---

func TestFormatMultiSummary_Empty(t *testing.T) {
	if got := FormatMultiSummary(nil); got != "No results." {
		t.Errorf("FormatMultiSummary(nil) = %q, want 'No results.'", got)
	}
}

func TestFormatMultiSummary_ContainsPositionsAndScores(t *testing.T) {
	results := []*providers.EvaluationResult{
		{Position: "backend", Score: 8, Summary: "s"},
		{Position: "devops", Score: 6, Summary: "s"},
	}
	got := FormatMultiSummary(results)
	if !strings.Contains(got, "backend") {
		t.Error("FormatMultiSummary: expected 'backend'")
	}
	if !strings.Contains(got, "8/10") {
		t.Error("FormatMultiSummary: expected '8/10'")
	}
	if !strings.Contains(got, "devops") {
		t.Error("FormatMultiSummary: expected 'devops'")
	}
}

// blocksText serializes Block Kit blocks to a lowercase JSON string for
// simple substring assertions in tests.
func blocksText(blocks interface{}) string {
	b, _ := json.Marshal(blocks)
	return strings.ToLower(string(b))
}
