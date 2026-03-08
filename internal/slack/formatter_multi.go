package slack

import (
	"fmt"
	"sort"
	"strings"

	slackgo "github.com/slack-go/slack"

	"github.com/aakash/resume-screener/internal/providers"
)

// FormatMultiEvaluation builds a Block Kit message for multiple evaluation
// results. Results are sorted descending by score; all are shown in full detail.
func FormatMultiEvaluation(results []*providers.EvaluationResult) []slackgo.Block {
	if len(results) == 0 {
		return []slackgo.Block{
			slackgo.NewSectionBlock(
				slackgo.NewTextBlockObject("mrkdwn", "No evaluation results returned.", false, false),
				nil, nil,
			),
		}
	}

	// Sort descending by score so the best matches appear first.
	sorted := make([]*providers.EvaluationResult, len(results))
	copy(sorted, results)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Score > sorted[j].Score
	})

	var blocks []slackgo.Block

	// Header
	blocks = append(blocks, slackgo.NewSectionBlock(
		slackgo.NewTextBlockObject("mrkdwn",
			fmt.Sprintf("*Resume evaluated against %d positions*", len(results)),
			false, false),
		nil, nil,
	))
	blocks = append(blocks, slackgo.NewDividerBlock())

	for _, r := range sorted {
		blocks = append(blocks, FormatEvaluation(r)...)
		blocks = append(blocks, slackgo.NewDividerBlock())
	}

	return blocks
}

// FormatMultiSummary builds a compact one-line-per-position summary string.
// Used when posting a brief acknowledgement before full results are ready.
func FormatMultiSummary(results []*providers.EvaluationResult) string {
	if len(results) == 0 {
		return "No results."
	}
	lines := make([]string, len(results))
	for i, r := range results {
		lines[i] = fmt.Sprintf("• *%s*: %d/10 — %s", r.Position, r.Score, scoreBand(r.Score))
	}
	return strings.Join(lines, "\n")
}
