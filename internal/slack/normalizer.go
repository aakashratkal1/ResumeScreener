package slack

import (
	"fmt"

	"github.com/aakash/resume-screener/internal/evaluation"
	"github.com/aakash/resume-screener/internal/position"
)

// NormalizeResult is the output of the request normalizer: an evaluation
// request ready for the shared engine, the Slack context for posting results,
// and a flag indicating whether ambiguity resolution is required.
type NormalizeResult struct {
	Request            *evaluation.Request
	SlackCtx           SlackContext
	AmbiguityRequired  bool
	AvailablePositions []string
}

// NormalizeRequest translates a Slack event into an internal EvaluationRequest
// using the shared position.Matcher. It is the architectural seam between
// Slack and the evaluation engine — the engine receives no Slack-specific types.
//
// Parameters:
//   - pdfBytes:         raw PDF content downloaded from Slack
//   - channelID:        Slack channel where the file was uploaded
//   - explicitPosition: optional position name from a slash command or button click
//   - slackCtx:         Slack metadata for posting the threaded reply
//   - matcher:          shared position.Matcher (reads channel-position-mapping.json)
func NormalizeRequest(
	pdfBytes []byte,
	channelID string,
	explicitPosition string,
	slackCtx SlackContext,
	matcher *position.Matcher,
) (*NormalizeResult, error) {
	resolved, err := matcher.Resolve(explicitPosition, channelID)
	if err != nil {
		return nil, fmt.Errorf("resolving position for channel %s: %w", channelID, err)
	}

	if resolved.AmbiguityRequired {
		return &NormalizeResult{
			SlackCtx:           slackCtx,
			AmbiguityRequired:  true,
			AvailablePositions: resolved.Available,
		}, nil
	}

	// The evaluation engine accepts a single position per request; if the
	// channel maps to multiple positions, we pick the first one here and the
	// file-shared handler loops over all of them.
	positionName := ""
	if len(resolved.Positions) > 0 {
		positionName = resolved.Positions[0]
	}

	return &NormalizeResult{
		Request: &evaluation.Request{
			ResumeData: pdfBytes,
			Position:   positionName,
			ChannelID:  channelID,
		},
		SlackCtx:          slackCtx,
		AmbiguityRequired: false,
	}, nil
}

// NormalizeMultiRequest returns one evaluation.Request per resolved position.
// Used by the file_shared handler to fan out evaluations when a channel maps
// to more than one position.
func NormalizeMultiRequest(
	pdfBytes []byte,
	channelID string,
	explicitPosition string,
	slackCtx SlackContext,
	matcher *position.Matcher,
) (*NormalizeResult, []*evaluation.Request, error) {
	resolved, err := matcher.Resolve(explicitPosition, channelID)
	if err != nil {
		return nil, nil, fmt.Errorf("resolving positions for channel %s: %w", channelID, err)
	}

	if resolved.AmbiguityRequired {
		return &NormalizeResult{
			SlackCtx:           slackCtx,
			AmbiguityRequired:  true,
			AvailablePositions: resolved.Available,
		}, nil, nil
	}

	requests := make([]*evaluation.Request, len(resolved.Positions))
	for i, pos := range resolved.Positions {
		requests[i] = &evaluation.Request{
			ResumeData: pdfBytes,
			Position:   pos,
			ChannelID:  channelID,
		}
	}

	return &NormalizeResult{
		SlackCtx:          slackCtx,
		AmbiguityRequired: false,
	}, requests, nil
}

// NormalizeLinkedInRequest returns one evaluation.Request per resolved position
// for LinkedIn profile evaluations. Similar to NormalizeMultiRequest but uses
// LinkedInURL instead of PDF bytes.
func NormalizeLinkedInRequest(
	linkedInURL string,
	channelID string,
	explicitPosition string,
	slackCtx SlackContext,
	matcher *position.Matcher,
) (*NormalizeResult, []*evaluation.Request, error) {
	resolved, err := matcher.Resolve(explicitPosition, channelID)
	if err != nil {
		return nil, nil, fmt.Errorf("resolving positions for channel %s: %w", channelID, err)
	}

	if resolved.AmbiguityRequired {
		return &NormalizeResult{
			SlackCtx:           slackCtx,
			AmbiguityRequired:  true,
			AvailablePositions: resolved.Available,
		}, nil, nil
	}

	requests := make([]*evaluation.Request, len(resolved.Positions))
	for i, pos := range resolved.Positions {
		requests[i] = &evaluation.Request{
			LinkedInURL: linkedInURL,
			Position:    pos,
			ChannelID:   channelID,
		}
	}

	return &NormalizeResult{
		SlackCtx:          slackCtx,
		AmbiguityRequired: false,
	}, requests, nil
}
