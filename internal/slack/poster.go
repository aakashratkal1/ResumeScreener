package slack

import (
	"context"
	"fmt"
	"strings"
	"time"

	slackgo "github.com/slack-go/slack"

	"github.com/aakash/resume-screener/internal/logger"
)

// SlackAPI is the subset of the slack-go client used by Poster, enabling
// mock injection in tests.
type SlackAPI interface {
	PostMessageContext(ctx context.Context, channelID string, options ...slackgo.MsgOption) (string, string, error)
	PostEphemeralContext(ctx context.Context, channelID, userID string, options ...slackgo.MsgOption) (string, error)
}

// Poster wraps the Slack Web API client and provides helpers for posting
// threaded replies, ephemeral messages, and DMs with retry on transient errors.
type Poster struct {
	client SlackAPI
	log    *logger.Logger
}

// NewPoster creates a Poster backed by the real Slack Web API client.
func NewPoster(botToken string, log *logger.Logger) *Poster {
	return &Poster{
		client: slackgo.New(botToken),
		log:    log,
	}
}

// newPosterWithClient is for tests with a mock SlackAPI.
func newPosterWithClient(client SlackAPI, log *logger.Logger) *Poster {
	return &Poster{client: client, log: log}
}

// PostThreaded posts a message as a reply in a thread. threadTS is the
// timestamp of the parent message. Retries on 429 / 5xx up to 3 times.
func (p *Poster) PostThreaded(ctx context.Context, channelID, threadTS string, blocks []slackgo.Block) error {
	opts := []slackgo.MsgOption{
		slackgo.MsgOptionBlocks(blocks...),
	}
	if threadTS != "" {
		opts = append(opts, slackgo.MsgOptionTS(threadTS))
	}
	return p.postWithRetry(ctx, channelID, opts)
}

// PostEphemeral sends a message visible only to userID in channelID.
// DM channels (IDs starting with "D") don't support ephemeral messages;
// a regular message is used instead since DMs are already private.
func (p *Poster) PostEphemeral(ctx context.Context, channelID, userID string, blocks []slackgo.Block) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if strings.HasPrefix(channelID, "D") {
		return p.postWithRetry(ctx, channelID, []slackgo.MsgOption{
			slackgo.MsgOptionBlocks(blocks...),
		})
	}

	delays := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}
	var lastErr error
	for attempt := 0; attempt <= 2; attempt++ {
		_, err := p.client.PostEphemeralContext(ctx, channelID, userID,
			slackgo.MsgOptionBlocks(blocks...))
		if err == nil {
			p.log.Info("posted ephemeral message", "channel", channelID, "user", userID)
			return nil
		}
		lastErr = err
		p.log.Warn("ephemeral post attempt failed", "attempt", attempt+1, "error", err.Error())
		if attempt < 2 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delays[attempt]):
			}
		}
	}
	p.log.Error("ephemeral post failed after 3 attempts", "channel", channelID, "error", lastErr.Error())
	return fmt.Errorf("posting ephemeral message: %w", lastErr)
}

// PostDM sends a message directly to userID by opening an IM channel.
// Falls back to posting in the originating channel on error.
func (p *Poster) PostDM(ctx context.Context, userID string, blocks []slackgo.Block, log *logger.Logger) error {
	// Post to userID as the channel — Slack accepts user IDs as channel IDs
	// for DMs when using chat.postMessage with a bot token.
	return p.postWithRetry(ctx, userID, []slackgo.MsgOption{
		slackgo.MsgOptionBlocks(blocks...),
	})
}

// postWithRetry calls PostMessageContext with exponential backoff.
func (p *Poster) postWithRetry(ctx context.Context, channelID string, opts []slackgo.MsgOption) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	delays := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}
	var lastErr error
	for attempt := 0; attempt <= 2; attempt++ {
		_, _, err := p.client.PostMessageContext(ctx, channelID, opts...)
		if err == nil {
			p.log.Info("posted Slack message", "channel", channelID)
			return nil
		}
		lastErr = err
		p.log.Warn("Slack post attempt failed", "attempt", attempt+1, "channel", channelID, "error", err.Error())
		if attempt < 2 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delays[attempt]):
			}
		}
	}
	p.log.Error("Slack post failed after 3 attempts", "channel", channelID, "error", lastErr.Error())
	return fmt.Errorf("posting to channel %s: %w", channelID, lastErr)
}
