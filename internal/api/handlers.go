package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aakash/resume-screener/internal/evaluation"
	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/requirements"
)

const maxUploadBytes = 10 << 20 // 10 MB

// Handler holds all HTTP handler dependencies.
type Handler struct {
	evaluator  *evaluation.Evaluator
	reqManager *requirements.Manager
	matcher    *position.Matcher
	modLogger  *ModificationLogger
	log        *logger.Logger
	llmTimeout time.Duration
}

// NewHandler creates the handler bundle.
func NewHandler(
	evaluator *evaluation.Evaluator,
	reqManager *requirements.Manager,
	matcher *position.Matcher,
	modLogger *ModificationLogger,
	log *logger.Logger,
	llmTimeout time.Duration,
) *Handler {
	return &Handler{
		evaluator:  evaluator,
		reqManager: reqManager,
		matcher:    matcher,
		modLogger:  modLogger,
		log:        log,
		llmTimeout: llmTimeout,
	}
}

// ---- POST /evaluate ---------------------------------------------------------

func (h *Handler) Evaluate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use POST")
		return
	}

	var pdfBytes []byte
	var position, channelID, linkedInURL string
	var parseErr error

	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		pdfBytes, position, channelID, linkedInURL, parseErr = parseMultipart(r)
	} else if strings.HasPrefix(ct, "application/json") {
		pdfBytes, position, channelID, linkedInURL, parseErr = parseJSONBody(r)
	} else {
		writeBadRequest(w, "unsupported_content_type", "use multipart/form-data or application/json")
		return
	}

	if parseErr != nil {
		writeBadRequest(w, "invalid_request", parseErr.Error())
		return
	}

	// Validate that at least one input source is provided
	if len(pdfBytes) == 0 && linkedInURL == "" {
		writeBadRequest(w, "no_input", "provide 'resume' PDF file or 'linkedin_url'")
		return
	}

	if position == "" && channelID == "" {
		writeBadRequest(w, "position_required", "provide 'position' or 'channel_id'")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.llmTimeout+10*time.Second)
	defer cancel()

	req := &evaluation.Request{
		ResumeData:  pdfBytes,
		LinkedInURL: linkedInURL,
		Position:    position,
		ChannelID:   channelID,
	}

	resp, err := h.evaluator.Evaluate(ctx, req)
	if err != nil {
		h.handleEvalError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *Handler) handleEvalError(w http.ResponseWriter, err error) {
	var ambiguity *evaluation.AmbiguityError
	if errors.As(err, &ambiguity) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error":               "position_required",
			"message":             "Position could not be determined. Please specify a position.",
			"available_positions": ambiguity.Available,
		})
		return
	}

	msg := err.Error()
	if strings.Contains(msg, "timed out") || strings.Contains(msg, "deadline exceeded") {
		writeTimeout(w, "evaluation timed out; please retry")
		return
	}
	h.log.Error("evaluation failed", "error", msg)
	writeInternalError(w, "evaluation failed; please retry")
}

// ---- GET /positions ---------------------------------------------------------

func (h *Handler) ListPositions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use GET")
		return
	}

	positions, err := h.reqManager.List()
	if err != nil {
		h.log.Error("listing positions failed", "error", err.Error())
		writeInternalError(w, "could not list positions")
		return
	}

	type positionItem struct {
		Name         string `json:"name"`
		Requirements string `json:"requirements"`
		LastModified string `json:"last_modified"`
	}
	items := make([]positionItem, len(positions))
	for i, p := range positions {
		items[i] = positionItem{
			Name:         p.Name,
			Requirements: p.Requirements,
			LastModified: p.LastModified.UTC().Format(time.RFC3339),
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"positions": items})
}

// ---- PUT /positions/{name} --------------------------------------------------

type modifyRequest struct {
	Mode    string `json:"mode"`    // "append" or "replace"
	Content string `json:"content"` // text to append or full replacement
	Confirm bool   `json:"confirm"` // false = preview only; true = apply
}

func (h *Handler) ModifyPosition(w http.ResponseWriter, r *http.Request, name string) {
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use PUT")
		return
	}

	var req modifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBadRequest(w, "invalid_request", "could not parse JSON body")
		return
	}

	if req.Mode != "append" && req.Mode != "replace" {
		writeBadRequest(w, "invalid_mode", "mode must be 'append' or 'replace'")
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		writeBadRequest(w, "empty_content", "content must not be empty")
		return
	}

	current, err := h.reqManager.Get(name)
	if err != nil {
		var notFound *requirements.NotFoundError
		if errors.As(err, &notFound) {
			writeNotFound(w, "position not found: "+name)
			return
		}
		writeInternalError(w, "could not load requirements")
		return
	}

	// Build the preview of what the updated content would look like.
	var updated string
	if req.Mode == "append" {
		updated = strings.TrimRight(current.Requirements, "\n") + "\n" + req.Content
	} else {
		updated = req.Content
	}

	// Preview only — do not apply.
	if !req.Confirm {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":               "preview",
			"message":              "Review the changes below. Re-submit with confirm:true to apply.",
			"current_requirements": current.Requirements,
			"updated_requirements": updated,
			"diff": map[string]any{
				"mode":          req.Mode,
				"content_added": req.Content,
			},
		})
		return
	}

	// Apply the change.
	if req.Mode == "append" {
		err = h.reqManager.Append(name, req.Content)
	} else {
		err = h.reqManager.Replace(name, req.Content)
	}
	if err != nil {
		h.log.Error("applying modification failed", "position", name, "error", err.Error())
		writeInternalError(w, "could not apply modification")
		return
	}

	_ = h.modLogger.Log(name, req.Mode, req.Content)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":  "success",
		"message": "Requirements updated for " + name,
	})
}

// ---- DELETE /positions/{name} -----------------------------------------------

func (h *Handler) DeletePosition(w http.ResponseWriter, r *http.Request, name string) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use DELETE")
		return
	}

	// Refuse deletion if the position is in active channel mappings.
	mapping, err := h.matcher.LoadMapping()
	if err == nil {
		var mappedChannels []string
		for channelID, positions := range mapping {
			for _, p := range positions {
				if p == name {
					mappedChannels = append(mappedChannels, channelID)
				}
			}
		}
		if len(mappedChannels) > 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error":            "position_in_use",
				"message":          "Remove the position from channel-position-mapping.json before deleting.",
				"mapped_channels":  mappedChannels,
			})
			return
		}
	}

	// Read requirements for archive before deletion.
	current, _ := h.reqManager.Get(name)

	if err := h.reqManager.Delete(name); err != nil {
		var notFound *requirements.NotFoundError
		if errors.As(err, &notFound) {
			writeNotFound(w, "position not found: "+name)
			return
		}
		writeInternalError(w, "could not delete position")
		return
	}

	resp := map[string]any{
		"status":  "success",
		"message": "Position '" + name + "' removed",
	}
	if current != nil {
		resp["archived_requirements"] = current.Requirements
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// ---- GET /health ------------------------------------------------------------

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	positions, _ := h.reqManager.List()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":           "ok",
		"positions_loaded": len(positions),
	})
}

// ---- request parsers --------------------------------------------------------

func parseMultipart(r *http.Request) (pdfBytes []byte, posName, channelID, linkedInURL string, err error) {
	if err = r.ParseMultipartForm(maxUploadBytes); err != nil {
		return nil, "", "", "", errors.New("could not parse multipart form")
	}

	linkedInURL = strings.TrimSpace(r.FormValue("linkedin_url"))

	// Resume file is optional if LinkedIn URL is provided
	file, _, err := r.FormFile("resume")
	if err == nil {
		defer file.Close()

		data, err := io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
		if err != nil {
			return nil, "", "", "", errors.New("could not read resume file")
		}
		if len(data) > maxUploadBytes {
			return nil, "", "", "", errors.New("resume file exceeds 10 MB limit")
		}
		pdfBytes = data
	}

	return pdfBytes,
		strings.TrimSpace(r.FormValue("position")),
		strings.TrimSpace(r.FormValue("channel_id")),
		linkedInURL,
		nil
}

func parseJSONBody(r *http.Request) (pdfBytes []byte, posName, channelID, linkedInURL string, err error) {
	var body struct {
		ResumeBase64 string `json:"resume_base64"`
		LinkedInURL  string `json:"linkedin_url"`
		Position     string `json:"position"`
		ChannelID    string `json:"channel_id"`
	}
	if err = json.NewDecoder(io.LimitReader(r.Body, maxUploadBytes+1024)).Decode(&body); err != nil {
		return nil, "", "", "", errors.New("could not parse JSON body")
	}

	linkedInURL = strings.TrimSpace(body.LinkedInURL)

	// Resume base64 is optional if LinkedIn URL is provided
	if body.ResumeBase64 != "" {
		data, err := base64.StdEncoding.DecodeString(body.ResumeBase64)
		if err != nil {
			return nil, "", "", "", errors.New("'resume_base64' is not valid base64")
		}
		if len(data) > maxUploadBytes {
			return nil, "", "", "", errors.New("resume file exceeds 10 MB limit")
		}
		pdfBytes = data
	}

	return pdfBytes, strings.TrimSpace(body.Position), strings.TrimSpace(body.ChannelID), linkedInURL, nil
}
