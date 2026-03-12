package slack

import (
	"context"
	"encoding/json"
	"fmt"

	slackgo "github.com/slack-go/slack"
)

// AmbiguityContext encodes the information needed to resume evaluation after
// the user clicks a position button. It is JSON-encoded into the button value.
type AmbiguityContext struct {
	FileID      string `json:"file_id,omitempty"`      // For PDF resume evaluations
	LinkedInURL string `json:"linkedin_url,omitempty"` // For LinkedIn profile evaluations
	ChannelID   string `json:"channel_id"`
	ThreadTS    string `json:"thread_ts"`
	UserID      string `json:"user_id"`
}

// BuildAmbiguityMessage constructs an ephemeral Block Kit message that lists
// available positions as buttons. Clicking a button encodes the AmbiguityContext
// as the button value so the interactive handler can resume evaluation.
func BuildAmbiguityMessage(positions []string, ambCtx AmbiguityContext) ([]slackgo.Block, error) {
	ctxJSON, err := json.Marshal(ambCtx)
	if err != nil {
		return nil, fmt.Errorf("encoding ambiguity context: %w", err)
	}

	blocks := []slackgo.Block{
		slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn",
				"*Which position should I evaluate this resume against?*\n"+
					"This channel isn't mapped to a position yet. Please choose one:",
				false, false),
			nil, nil,
		),
	}

	// Build one button per position (Slack limits to 5 per action block).
	// Split into multiple action blocks if needed.
	const maxButtonsPerBlock = 5
	for i := 0; i < len(positions); i += maxButtonsPerBlock {
		end := i + maxButtonsPerBlock
		if end > len(positions) {
			end = len(positions)
		}
		chunk := positions[i:end]

		elements := make([]slackgo.BlockElement, len(chunk))
		for j, pos := range chunk {
			// Encode position + context in the button value.
			val := fmt.Sprintf("%s|%s", pos, string(ctxJSON))
			elements[j] = slackgo.NewButtonBlockElement(
				ActionIDSelectPosition,
				val,
				slackgo.NewTextBlockObject("plain_text", pos, false, false),
			)
		}
		blocks = append(blocks, slackgo.NewActionBlock("", elements...))
	}

	return blocks, nil
}

// PostAmbiguityPrompt sends an ephemeral position-picker message to the user.
func PostAmbiguityPrompt(
	ctx context.Context,
	poster *Poster,
	positions []string,
	ambCtx AmbiguityContext,
) error {
	blocks, err := BuildAmbiguityMessage(positions, ambCtx)
	if err != nil {
		return err
	}
	return poster.PostEphemeral(ctx, ambCtx.ChannelID, ambCtx.UserID, blocks)
}
