package slack

import (
	"encoding/json"
	"net/http"

	"github.com/aakash/resume-screener/internal/logger"
)

// EventHandler is the top-level HTTP handler registered at SLACK_WEBHOOK_PATH
// (default /slack/events). It handles URL verification, dispatches file_shared
// and app_mention events to their respective handlers, and acknowledges all
// recognised events with HTTP 200 immediately.
type EventHandler struct {
	fileSharedHandler  fileSharedHandlerFunc
	appMentionHandler  appMentionHandlerFunc
	slashHandlers      map[string]slashHandlerFunc
	log                *logger.Logger
}

type fileSharedHandlerFunc func(ev InnerEvent)
type appMentionHandlerFunc func(ev InnerEvent)
type slashHandlerFunc func(w http.ResponseWriter, p SlashPayload)

// NewEventHandler constructs an EventHandler wired with the provided sub-handlers.
func NewEventHandler(
	onFileShared fileSharedHandlerFunc,
	onAppMention appMentionHandlerFunc,
	slashHandlers map[string]slashHandlerFunc,
	log *logger.Logger,
) *EventHandler {
	return &EventHandler{
		fileSharedHandler: onFileShared,
		appMentionHandler: onAppMention,
		slashHandlers:     slashHandlers,
		log:               log,
	}
}

// ServeHTTP dispatches inbound Slack Event API requests.
func (h *EventHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Slash commands arrive as application/x-www-form-urlencoded.
	ct := r.Header.Get("Content-Type")
	if ct == "application/x-www-form-urlencoded" {
		h.handleSlashCommand(w, r)
		return
	}

	var env EventEnvelope
	if err := json.NewDecoder(r.Body).Decode(&env); err != nil {
		h.log.Error("slack: failed to decode event JSON", "error", err.Error())
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	h.log.Info("slack: event received", "type", env.Type, "team_id", env.TeamID)

	switch env.Type {
	case EventTypeURLVerification:
		h.log.Info("slack: responding to url_verification challenge")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"challenge": env.Challenge})

	case EventTypeEventCallback:
		h.log.Info("slack: event_callback dispatching",
			"inner_type", env.Event.Type,
			"channel", env.Event.ChannelID,
			"user", env.Event.UserID,
			"file_id", env.Event.FileID,
		)
		// Acknowledge immediately; process in background.
		w.WriteHeader(http.StatusOK)
		h.dispatchEvent(env.Event)

	default:
		h.log.Warn("slack: unrecognised event type", "type", env.Type)
		w.WriteHeader(http.StatusOK)
	}
}

func (h *EventHandler) dispatchEvent(ev InnerEvent) {
	switch ev.Type {
	case EventTypeFileShared:
		if h.fileSharedHandler != nil {
			h.log.Info("slack: dispatching file_shared handler", "file_id", ev.FileID, "channel", ev.ChannelID)
			go h.fileSharedHandler(ev)
		} else {
			h.log.Warn("slack: no file_shared handler registered")
		}
	case EventTypeAppMention:
		if h.appMentionHandler != nil {
			h.log.Info("slack: dispatching app_mention handler", "channel", ev.ChannelID, "user", ev.UserID)
			go h.appMentionHandler(ev)
		} else {
			h.log.Warn("slack: no app_mention handler registered")
		}
	default:
		h.log.Warn("slack: unrecognised inner event type", "type", ev.Type)
	}
}

func (h *EventHandler) handleSlashCommand(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.log.Error("slack: failed to parse slash command form", "error", err.Error())
		http.Error(w, "could not parse form", http.StatusBadRequest)
		return
	}
	p := SlashPayload{
		Command:     r.FormValue("command"),
		Text:        r.FormValue("text"),
		ChannelID:   r.FormValue("channel_id"),
		UserID:      r.FormValue("user_id"),
		ResponseURL: r.FormValue("response_url"),
		TriggerID:   r.FormValue("trigger_id"),
		ThreadTS:    r.FormValue("thread_ts"),
	}
	h.log.Info("slack: slash command received", "command", p.Command, "channel", p.ChannelID, "user", p.UserID, "text", p.Text)
	fn, ok := h.slashHandlers[p.Command]
	if !ok {
		h.log.Warn("slack: unrecognised slash command", "command", p.Command)
		w.WriteHeader(http.StatusOK)
		return
	}
	fn(w, p)
}
