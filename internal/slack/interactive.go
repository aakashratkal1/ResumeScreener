package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/aakash/resume-screener/internal/evaluation"
	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/providers"
	"github.com/aakash/resume-screener/internal/requirements"

	slackgo "github.com/slack-go/slack"
)

// InteractiveHandler handles POST /slack/interactive — Slack's interactive
// components endpoint for button clicks and select menus.
type InteractiveHandler struct {
	evaluator  *evaluation.Evaluator
	reqManager *requirements.Manager
	modLogger  modificationLogger
	downloader *FileDownloader
	poster     *Poster
	pending    *pendingStore
	log        *logger.Logger
}

// modificationLogger is the subset of api.ModificationLogger used here,
// defined as an interface to avoid an import cycle with the api package.
type modificationLogger interface {
	Log(position, mode, content string) error
}

// NewInteractiveHandler constructs the handler with its dependencies.
func NewInteractiveHandler(
	evaluator *evaluation.Evaluator,
	reqManager *requirements.Manager,
	modLogger modificationLogger,
	downloader *FileDownloader,
	poster *Poster,
	pending *pendingStore,
	log *logger.Logger,
) *InteractiveHandler {
	return &InteractiveHandler{
		evaluator:  evaluator,
		reqManager: reqManager,
		modLogger:  modLogger,
		downloader: downloader,
		poster:     poster,
		pending:    pending,
		log:        log,
	}
}

// ServeHTTP handles POST /slack/interactive.
func (h *InteractiveHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.log.Info("slack: interactive request received")

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		h.log.Error("slack: failed to parse interactive form", "error", err.Error())
		http.Error(w, "could not parse form", http.StatusBadRequest)
		return
	}

	var payload InteractivePayload
	if err := json.Unmarshal([]byte(r.FormValue("payload")), &payload); err != nil {
		h.log.Error("slack: failed to decode interactive payload", "error", err.Error())
		http.Error(w, "invalid payload JSON", http.StatusBadRequest)
		return
	}

	h.log.Info("slack: interactive payload decoded",
		"type", payload.Type,
		"channel", payload.Channel.ID,
		"user", payload.User.ID,
		"actions", len(payload.Actions),
	)

	// Respond within Slack's 3-second timeout; process async if needed.
	w.WriteHeader(http.StatusOK)

	for _, action := range payload.Actions {
		h.log.Info("slack: dispatching interactive action", "action_id", action.ActionID)
		h.dispatchAction(action, payload)
	}
}

func (h *InteractiveHandler) dispatchAction(action BlockAction, payload InteractivePayload) {
	switch action.ActionID {
	case ActionIDSelectPosition:
		go h.handlePositionSelect(action, payload)
	case ActionIDConfirmRequirements:
		go h.handleReqConfirm(action, payload)
	case ActionIDCancelRequirements:
		go h.handleReqCancel(action, payload)
	default:
		h.log.Warn("unrecognised interactive action", "action_id", action.ActionID)
	}
}

// handlePositionSelect resumes evaluation after user picks a position.
func (h *InteractiveHandler) handlePositionSelect(action BlockAction, payload InteractivePayload) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	// Value format: "<position>|<AmbiguityContextJSON>"
	parts := strings.SplitN(action.Value, "|", 2)
	if len(parts) != 2 {
		h.log.Error("invalid position select value", "value", action.Value)
		return
	}
	position := parts[0]
	var ambCtx AmbiguityContext
	if err := json.Unmarshal([]byte(parts[1]), &ambCtx); err != nil {
		h.log.Error("decoding ambiguity context", "error", err.Error())
		return
	}

	var req *evaluation.Request

	// Handle either PDF resume or LinkedIn profile evaluation
	if ambCtx.LinkedInURL != "" {
		// LinkedIn profile evaluation
		h.log.Info("evaluating LinkedIn profile after position select", "url", ambCtx.LinkedInURL, "position", position)
		req = &evaluation.Request{
			LinkedInURL: ambCtx.LinkedInURL,
			Position:    position,
			ChannelID:   ambCtx.ChannelID,
		}
	} else if ambCtx.FileID != "" {
		// PDF resume evaluation - download the file again (we don't cache it between interactions)
		pdfBytes, err := h.downloader.Download(ctx, ambCtx.FileID)
		if err != nil {
			h.log.Error("re-downloading file after position select", "error", err.Error())
			_ = h.poster.PostThreaded(ctx, ambCtx.ChannelID, ambCtx.ThreadTS,
				errorBlocks("Failed to download the resume file. Please try again."))
			return
		}
		req = &evaluation.Request{
			ResumeData: pdfBytes,
			Position:   position,
			ChannelID:  ambCtx.ChannelID,
		}
	} else {
		h.log.Error("ambiguity context missing both FileID and LinkedInURL")
		_ = h.poster.PostThreaded(ctx, ambCtx.ChannelID, ambCtx.ThreadTS,
			errorBlocks("Invalid evaluation context. Please try again."))
		return
	}

	resp, err := h.evaluator.Evaluate(ctx, req)
	if err != nil {
		h.log.Error("evaluation after position select", "error", err.Error())
		_ = h.poster.PostThreaded(ctx, ambCtx.ChannelID, ambCtx.ThreadTS,
			errorBlocks("Evaluation failed. Please try again."))
		return
	}

	results := resp.Evaluations
	resultPtrs := make([]*providers.EvaluationResult, len(results))
	for i := range results {
		resultPtrs[i] = &results[i]
	}

	var blocks []slackgo.Block
	if len(resultPtrs) == 1 {
		blocks = FormatEvaluation(resultPtrs[0])
	} else {
		blocks = FormatMultiEvaluation(resultPtrs)
	}
	_ = h.poster.PostThreaded(ctx, ambCtx.ChannelID, ambCtx.ThreadTS, blocks)
}

// handleReqConfirm applies a pending requirements modification.
func (h *InteractiveHandler) handleReqConfirm(action BlockAction, payload InteractivePayload) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	update, ok := h.pending.take(action.Value)
	if !ok {
		h.log.Error("pending update not found (expired or already used)", "id", action.Value)
		replaceOriginalMessage(payload.ResponseURL, errorBlocks("This confirmation has expired. Please run /update-requirements again."))
		_ = h.poster.PostEphemeral(ctx, payload.Channel.ID, payload.User.ID,
			errorBlocks("This confirmation has expired. Please run /update-requirements again."))
		return
	}

	var applyErr error
	if update.mode == "append" {
		applyErr = h.reqManager.Append(update.posName, update.content)
	} else {
		applyErr = h.reqManager.Replace(update.posName, update.content)
	}

	if applyErr != nil {
		h.log.Error("applying requirements modification", "error", applyErr.Error())
		replaceOriginalMessage(payload.ResponseURL, previewWithStatus(update.previewText, errorBlocks("Failed to apply the requirements change. Please try again.")))
		// _ = h.poster.PostEphemeral(ctx, payload.Channel.ID, payload.User.ID,
		// 	errorBlocks("Failed to apply the requirements change. Please try again."))
		return
	}

	_ = h.modLogger.Log(update.posName, update.mode, update.content)

	replaceOriginalMessage(payload.ResponseURL, previewWithStatus(update.previewText,
		infoBlocks(":white_check_mark: Requirements for *"+update.posName+"* updated successfully.")))
	// _ = h.poster.PostEphemeral(ctx, payload.Channel.ID, payload.User.ID,
	// 	infoBlocks(":white_check_mark: Requirements for *"+update.posName+"* updated successfully."))
}

// handleReqCancel discards a pending requirements modification.
func (h *InteractiveHandler) handleReqCancel(action BlockAction, payload InteractivePayload) {
	// Remove from the pending store so the ID can't be used again.
	update, _ := h.pending.take(action.Value)
	replaceOriginalMessage(payload.ResponseURL, previewWithStatus(update.previewText,
		infoBlocks(":x: Requirements update cancelled — no changes were made.")))
}

// previewWithStatus combines the original preview text block with one or more
// status blocks, producing a block list suitable for replace_original.
func previewWithStatus(previewText string, statusBlocks []slackgo.Block) []slackgo.Block {
	var blocks []slackgo.Block
	if previewText != "" {
		blocks = append(blocks, slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn", previewText, false, false),
			nil, nil,
		))
		blocks = append(blocks, slackgo.NewDividerBlock())
	}
	return append(blocks, statusBlocks...)
}

// replaceOriginalMessage posts to responseURL with replace_original:true and
// the given blocks, replacing the interactive message (removing its buttons).
func replaceOriginalMessage(responseURL string, blocks []slackgo.Block) {
	if responseURL == "" {
		return
	}
	type replaceBody struct {
		ReplaceOriginal bool            `json:"replace_original"`
		Blocks          []slackgo.Block `json:"blocks"`
	}
	b, _ := json.Marshal(replaceBody{ReplaceOriginal: true, Blocks: blocks})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := newHTTPRequest(ctx, "POST", responseURL, bytes.NewReader(b))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&httpClientImpl{}).Do(req)
	if err != nil {
		return
	}
	resp.Body.Close()
}

// errorBlocks returns a simple error Block Kit message.
func errorBlocks(msg string) []slackgo.Block {
	return []slackgo.Block{
		slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn", ":warning: "+msg, false, false),
			nil, nil,
		),
	}
}

// infoBlocks returns a simple informational Block Kit message.
func infoBlocks(msg string) []slackgo.Block {
	return []slackgo.Block{
		slackgo.NewSectionBlock(
			slackgo.NewTextBlockObject("mrkdwn", msg, false, false),
			nil, nil,
		),
	}
}
