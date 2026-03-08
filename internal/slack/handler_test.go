package slack

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/aakash/resume-screener/internal/logger"
	"os"
)

func newTestHandler(t *testing.T) *EventHandler {
	t.Helper()
	log := logger.New("error", os.Stderr)
	return NewEventHandler(nil, nil, nil, log)
}

func TestEventRouter_URLVerification(t *testing.T) {
	h := newTestHandler(t)

	body, _ := json.Marshal(EventEnvelope{
		Type:      EventTypeURLVerification,
		Challenge: "abc123",
	})
	req := httptest.NewRequest(http.MethodPost, "/slack/events", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	var resp map[string]string
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	if resp["challenge"] != "abc123" {
		t.Errorf("challenge = %q, want abc123", resp["challenge"])
	}
}

func TestEventRouter_FileSharedDispatched(t *testing.T) {
	called := make(chan InnerEvent, 1)
	log := logger.New("error", os.Stderr)
	h := NewEventHandler(
		func(ev InnerEvent) { called <- ev },
		nil, nil, log,
	)

	body, _ := json.Marshal(EventEnvelope{
		Type: EventTypeEventCallback,
		Event: InnerEvent{
			Type:   EventTypeFileShared,
			FileID: "F123",
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	// Wait for goroutine.
	ev := <-called
	if ev.FileID != "F123" {
		t.Errorf("file_id = %q, want F123", ev.FileID)
	}
}

func TestEventRouter_AppMentionDispatched(t *testing.T) {
	called := make(chan InnerEvent, 1)
	log := logger.New("error", os.Stderr)
	h := NewEventHandler(nil,
		func(ev InnerEvent) { called <- ev },
		nil, log,
	)

	body, _ := json.Marshal(EventEnvelope{
		Type: EventTypeEventCallback,
		Event: InnerEvent{
			Type: EventTypeAppMention,
			Text: "help",
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	ev := <-called
	if ev.Text != "help" {
		t.Errorf("text = %q, want help", ev.Text)
	}
}

func TestEventRouter_UnknownEventReturns200(t *testing.T) {
	h := newTestHandler(t)
	body, _ := json.Marshal(EventEnvelope{Type: "unknown_type"})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestEventRouter_SlashCommandDispatched(t *testing.T) {
	called := make(chan SlashPayload, 1)
	log := logger.New("error", os.Stderr)
	h := NewEventHandler(nil, nil, map[string]slashHandlerFunc{
		"/test-cmd": func(w http.ResponseWriter, p SlashPayload) {
			called <- p
		},
	}, log)

	form := url.Values{
		"command":    {"/test-cmd"},
		"text":       {"hello"},
		"channel_id": {"C123"},
		"user_id":    {"U456"},
	}
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	p := <-called
	if p.Command != "/test-cmd" {
		t.Errorf("command = %q, want /test-cmd", p.Command)
	}
	if p.ChannelID != "C123" {
		t.Errorf("channel_id = %q, want C123", p.ChannelID)
	}
}
