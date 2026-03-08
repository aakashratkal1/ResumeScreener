package slack

import (
	"context"
	"time"

	"github.com/aakash/resume-screener/internal/evaluation"
	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/providers"

	slackgo "github.com/slack-go/slack"
)

// FileSharedHandler implements the file_shared event end-to-end:
// download → normalise → evaluate → post results (or ambiguity prompt).
type FileSharedHandler struct {
	evaluator  *evaluation.Evaluator
	matcher    *position.Matcher
	downloader *FileDownloader
	poster     *Poster
	log        *logger.Logger
}

// NewFileSharedHandler constructs the handler.
func NewFileSharedHandler(
	evaluator *evaluation.Evaluator,
	matcher *position.Matcher,
	downloader *FileDownloader,
	poster *Poster,
	log *logger.Logger,
) *FileSharedHandler {
	return &FileSharedHandler{
		evaluator:  evaluator,
		matcher:    matcher,
		downloader: downloader,
		poster:     poster,
		log:        log,
	}
}

// Handle is called from the event router in a goroutine.
// It never blocks the HTTP handler; all errors are reported to Slack via DM or thread.
func (h *FileSharedHandler) Handle(ev InnerEvent) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	slackCtx := SlackContext{
		ChannelID: ev.ChannelID,
		ThreadTS:  ev.EventTimestamp,
		UserID:    ev.UserID,
	}

	h.log.Info("file_shared event received", "file_id", ev.FileID, "channel", ev.ChannelID)

	// 1. Download the file.
	pdfBytes, err := h.downloader.Download(ctx, ev.FileID)
	if err != nil {
		h.log.Error("file download failed", "file_id", ev.FileID, "error", err.Error())
		_ = h.poster.PostEphemeral(ctx, slackCtx.ChannelID, slackCtx.UserID,
			errorBlocks("I couldn't download or read the file. Please make sure it's a text-based PDF."))
		return
	}

	// 2. Resolve positions via channel mapping.
	norm, requests, err := NormalizeMultiRequest(pdfBytes, ev.ChannelID, "", slackCtx, h.matcher)
	if err != nil {
		h.log.Error("normalising request", "error", err.Error())
		_ = h.poster.PostEphemeral(ctx, slackCtx.ChannelID, slackCtx.UserID,
			errorBlocks("Something went wrong resolving positions. Please try again."))
		return
	}

	// 3. Ambiguity — channel not mapped to any position.
	if norm.AmbiguityRequired {
		h.log.Info("ambiguity: channel not mapped", "channel", ev.ChannelID)
		ambCtx := AmbiguityContext{
			FileID:    ev.FileID,
			ChannelID: ev.ChannelID,
			ThreadTS:  ev.EventTimestamp,
			UserID:    ev.UserID,
		}
		if postErr := PostAmbiguityPrompt(ctx, h.poster, norm.AvailablePositions, ambCtx); postErr != nil {
			h.log.Error("posting ambiguity prompt", "error", postErr.Error())
		}
		return
	}

	// 4. Evaluate against each resolved position.
	results := make([]*providers.EvaluationResult, 0, len(requests))
	for _, req := range requests {
		resp, evalErr := h.evaluator.Evaluate(ctx, req)
		if evalErr != nil {
			h.log.Error("evaluation failed", "position", req.Position, "error", evalErr.Error())
			continue
		}
		for i := range resp.Evaluations {
			results = append(results, &resp.Evaluations[i])
		}
	}

	if len(results) == 0 {
		_ = h.poster.PostEphemeral(ctx, slackCtx.ChannelID, slackCtx.UserID,
			errorBlocks("Evaluation failed for all positions. Please check that the resume is readable."))
		return
	}

	// 5. Format and post results.
	var blocks []slackgo.Block
	if len(results) == 1 {
		blocks = FormatEvaluation(results[0])
	} else {
		blocks = FormatMultiEvaluation(results)
	}

	if postErr := h.poster.PostThreaded(ctx, slackCtx.ChannelID, slackCtx.ThreadTS, blocks); postErr != nil {
		h.log.Error("posting evaluation results", "error", postErr.Error())
	}
}
