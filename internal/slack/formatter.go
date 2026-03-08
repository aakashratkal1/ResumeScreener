package slack

import (
	"fmt"
	"strings"

	slackgo "github.com/slack-go/slack"

	"github.com/aakash/resume-screener/internal/providers"
)

// scoreColor returns a Slack attachment color based on the 1-10 score band.
func scoreColor(score int) string {
	switch {
	case score >= 7:
		return "#36a64f" // green
	case score >= 5:
		return "#e8a838" // yellow
	default:
		return "#cc0000" // red
	}
}

// scoreBand returns a human-readable label for the score.
func scoreBand(score int) string {
	switch {
	case score >= 9:
		return "Exceptional"
	case score >= 7:
		return "Strong"
	case score >= 5:
		return "Partial match"
	case score >= 3:
		return "Weak"
	default:
		return "Poor"
	}
}

// FormatEvaluation builds a Block Kit message for a single EvaluationResult.
func FormatEvaluation(result *providers.EvaluationResult) []slackgo.Block {
	scoreText := fmt.Sprintf("*%s* — Score: *%d/10*", result.Position, result.Score)
	band := scoreBand(result.Score)

	blocks := []slackgo.Block{
		// Header: position + score
		slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn", scoreText, false, false),
			nil, nil,
		),
		// Score band label
		slackgo.NewContextBlock("",
			slackgo.NewTextBlockObject("mrkdwn",
				fmt.Sprintf(":chart_with_upwards_trend: %s", band), false, false),
		),
		slackgo.NewDividerBlock(),
		// Summary
		slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn",
				fmt.Sprintf("*Summary*\n%s", result.Summary), false, false),
			nil, nil,
		),
	}

	// Strengths
	if len(result.Strengths) > 0 {
		blocks = append(blocks, slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn",
				"*Strengths*\n"+bulletList(result.Strengths), false, false),
			nil, nil,
		))
	}

	// Gaps
	if len(result.Gaps) > 0 {
		blocks = append(blocks, slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn",
				"*Gaps*\n"+bulletList(result.Gaps), false, false),
			nil, nil,
		))
	}

	// Reasoning
	if result.Reasoning != "" {
		blocks = append(blocks, slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn",
				"*Reasoning:*\n"+result.Reasoning, false, false),
				nil, nil,
		))
	}

	return blocks
}

// bulletList formats a string slice as a Slack mrkdwn bullet list.
func bulletList(items []string) string {
	lines := make([]string, len(items))
	for i, item := range items {
		lines[i] = "• " + item
	}
	return strings.Join(lines, "\n")
}

// truncate shortens s to at most maxLen runes, appending "…" if truncated.
func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-1]) + "…"
}
