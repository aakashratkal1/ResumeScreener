package slack

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	slackgo "github.com/slack-go/slack"

	"github.com/aakash/resume-screener/internal/evaluation"
	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/providers"
	"github.com/aakash/resume-screener/internal/requirements"
)

// CommandHandlers holds all slash-command handler functions and their
// shared dependencies. Each handler is registered in the EventHandler's
// slashHandlers map by command name.
type CommandHandlers struct {
	evaluator  *evaluation.Evaluator
	reqManager *requirements.Manager
	matcher    *position.Matcher
	downloader *FileDownloader
	poster     *Poster
	pending    *pendingStore
	log        *logger.Logger
}

// NewCommandHandlers constructs the command handler bundle.
func NewCommandHandlers(
	evaluator *evaluation.Evaluator,
	reqManager *requirements.Manager,
	matcher *position.Matcher,
	downloader *FileDownloader,
	poster *Poster,
	pending *pendingStore,
	log *logger.Logger,
) *CommandHandlers {
	return &CommandHandlers{
		evaluator:  evaluator,
		reqManager: reqManager,
		matcher:    matcher,
		downloader: downloader,
		poster:     poster,
		pending:    pending,
		log:        log,
	}
}

// Map returns the slash command handler map for use with NewEventHandler.
// Screening is triggered only via @mention in the PDF's thread.
func (c *CommandHandlers) Map() map[string]slashHandlerFunc {
	return map[string]slashHandlerFunc{
		"/update-requirements": c.UpdateRequirements,
	}
}

// ----  /screen-resume  -------------------------------------------------------

// ScreenResume handles /screen-resume [position].
// It automatically finds the most recent PDF uploaded to the channel and
// evaluates it against the given position (or the channel-mapped position).
func (c *CommandHandlers) ScreenResume(w http.ResponseWriter, p SlashPayload) {
	parts := strings.Fields(p.Text)
	explicitPosition := ""
	if len(parts) > 0 {
		explicitPosition = parts[0]
	}
	c.log.Info("slack: screen-resume starting", "channel", p.ChannelID, "position", explicitPosition)
	n, err := writeEphemeral(w, ":hourglass: Finding most recent PDF and evaluating…")
	c.log.Info("slack: screen-resume ack written", "bytes", n, "err", err)
	go c.runScreenResume(explicitPosition, p)
}

func (c *CommandHandlers) runScreenResume(explicitPosition string, p SlashPayload) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	slackCtx := SlackContext{
		ChannelID: p.ChannelID,
		UserID:    p.UserID,
	}

	var fileID string
	var err error
	if p.ThreadTS != "" {
		fileID, err = c.downloader.FindPDFIDInThread(ctx, p.ChannelID, p.ThreadTS)
	} else {
		fileID, err = c.downloader.FindRecentPDFID(ctx, p.ChannelID)
	}
	if err != nil {
		c.postResponseURL(p.ResponseURL, ":warning: "+err.Error())
		return
	}

	pdfBytes, err := c.downloader.Download(ctx, fileID)
	if err != nil {
		c.postResponseURL(p.ResponseURL, fmt.Sprintf(":warning: Couldn't download the resume: %s", err.Error()))
		return
	}

	norm, requests, err := NormalizeMultiRequest(pdfBytes, p.ChannelID, explicitPosition, slackCtx, c.matcher)
	if err != nil {
		c.postResponseURL(p.ResponseURL, ":warning: Couldn't resolve position. "+err.Error())
		return
	}

	if norm.AmbiguityRequired {
		ambCtx := AmbiguityContext{
			FileID:    fileID,
			ChannelID: p.ChannelID,
			UserID:    p.UserID,
		}
		if postErr := PostAmbiguityPrompt(ctx, c.poster, norm.AvailablePositions, ambCtx); postErr != nil {
			c.log.Error("posting ambiguity prompt from screen-resume", "error", postErr.Error())
		}
		return
	}

	results := make([]*providers.EvaluationResult, 0, len(requests))
	for _, req := range requests {
		resp, evalErr := c.evaluator.Evaluate(ctx, req)
		if evalErr != nil {
			c.log.Error("evaluation in screen-resume", "position", req.Position, "error", evalErr.Error())
			continue
		}
		for i := range resp.Evaluations {
			results = append(results, &resp.Evaluations[i])
		}
	}

	if len(results) == 0 {
		c.postResponseURL(p.ResponseURL, ":warning: Evaluation failed. Please check that the file is a readable PDF.")
		return
	}

	var blocks []slackgo.Block
	if len(results) == 1 {
		blocks = FormatEvaluation(results[0])
	} else {
		blocks = FormatMultiEvaluation(results)
	}

	_ = c.poster.PostThreaded(ctx, p.ChannelID, "", blocks)
}

// ----  /update-requirements  -------------------------------------------------

// UpdateRequirements handles /update-requirements <position> <append|replace> <content>.
func (c *CommandHandlers) UpdateRequirements(w http.ResponseWriter, p SlashPayload) {
	// Validate first — the HTTP response is not flushed until this handler
	// returns, so all validation must happen before writeEphemeral is called.
	parts := strings.SplitN(strings.TrimSpace(p.Text), " ", 3)
	if len(parts) < 3 {
		n, err := writeEphemeral(w, ":warning: Usage: `/update-requirements <position> <append|replace> <content>`")
		c.log.Info("slack: update-requirements usage response written", "bytes", n, "err", err)
		return
	}

	posName := parts[0]
	mode := strings.ToLower(parts[1])
	content := parts[2]

	if mode != "append" && mode != "replace" {
		n, err := writeEphemeral(w, ":warning: Mode must be `append` or `replace`.")
		c.log.Info("slack: update-requirements bad mode response written", "bytes", n, "err", err)
		return
	}

	c.log.Info("slack: update-requirements starting", "position", posName, "mode", mode)
	n, err := writeEphemeral(w, ":hourglass: Preparing preview…")
	c.log.Info("slack: update-requirements ack written", "bytes", n, "err", err)
	go c.runUpdateRequirements(posName, mode, content, p)
}

func (c *CommandHandlers) runUpdateRequirements(posName, mode, content string, p SlashPayload) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	current, err := c.reqManager.Get(posName)
	if err != nil {
		c.postResponseURL(p.ResponseURL, fmt.Sprintf(":warning: Position `%s` not found.", posName))
		return
	}

	// Build a preview that always makes the change visible regardless of
	// requirements length. For append, show the new content being added
	// separately (not buried at the end of the assembled proposed text).
	// Slack section blocks allow up to 3000 chars per text object.
	var previewText string
	if mode == "append" {
		previewText = fmt.Sprintf(
			"*Preview: appending to requirements for `%s`*\n\n"+
				"*Adding:*\n```%s```\n\n"+
				"*Current requirements:*\n```%s```",
			posName,
			content,
			truncate(current.Requirements, 1200),
		)
	} else {
		previewText = fmt.Sprintf(
			"*Preview: replacing requirements for `%s`*\n\n"+
				"*New requirements:*\n```%s```\n\n"+
				"*Current requirements (replaced):*\n```%s```",
			posName,
			truncate(content, 1200),
			truncate(current.Requirements, 600),
		)
	}

	// Store the full content server-side; put only the short ID in the button.
	pendingID := c.pending.put(mode, posName, content, previewText)

	blocks := []slackgo.Block{
		slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn", previewText, false, false),
			nil, nil,
		),
		slackgo.NewActionBlock("",
			slackgo.NewButtonBlockElement(
				ActionIDConfirmRequirements,
				pendingID,
				slackgo.NewTextBlockObject("plain_text", "✓ Confirm", false, false),
			),
			slackgo.NewButtonBlockElement(
				ActionIDCancelRequirements,
				pendingID,
				slackgo.NewTextBlockObject("plain_text", "✗ Cancel", false, false),
			),
		),
	}

	_ = c.poster.PostEphemeral(ctx, p.ChannelID, p.UserID, blocks)
}

// postResponseURL sends a delayed response to Slack via the response_url.
func (c *CommandHandlers) postResponseURL(responseURL, text string) {
	if responseURL == "" {
		return
	}
	body := fmt.Sprintf(`{"response_type":"ephemeral","text":%q}`, text)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := newHTTPRequest(ctx, "POST", responseURL, strings.NewReader(body))
	if err != nil {
		c.log.Error("building response_url request", "error", err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	client := &httpClientImpl{}
	resp, err := client.Do(req)
	if err != nil {
		c.log.Error("posting to response_url", "error", err.Error())
		return
	}
	resp.Body.Close()
}

// writeEphemeral writes an immediate ephemeral JSON response to w and returns
// the number of bytes written and any error, for diagnostic logging.
func writeEphemeral(w http.ResponseWriter, text string) (int, error) {
	w.Header().Set("Content-Type", "application/json")
	ack, _ := json.Marshal(map[string]string{
		"response_type": "ephemeral",
		"text":          text,
	})
	return w.Write(ack)
}
