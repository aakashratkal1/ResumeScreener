package slack

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/requirements"
)

// noFilesClient is a stub HTTPClient that always returns an empty files.list
// response, so the goroutine in ScreenResume exits cleanly without a real Slack API.
type noFilesClient struct{}

func (c *noFilesClient) Do(_ *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(`{"ok":true,"files":[]}`)),
	}, nil
}

// newTestCommandHandlers creates a CommandHandlers with minimal dependencies,
// suitable for testing only the synchronous ACK/validation logic. The downloader
// uses a stub HTTP client that returns an empty files list so the background
// goroutine exits cleanly without hitting the real Slack API.
func newTestCommandHandlers(t *testing.T) *CommandHandlers {
	t.Helper()
	log := logger.New("error", os.Stderr)
	dl := newFileDownloaderWithClient("fake-token", &noFilesClient{})
	return NewCommandHandlers(nil, nil, nil, dl, nil, newPendingStore(), log)
}

func ackBody(rec *httptest.ResponseRecorder) map[string]string {
	var m map[string]string
	_ = json.NewDecoder(rec.Body).Decode(&m)
	return m
}

// --- Map ---

func TestCommandHandlers_Map(t *testing.T) {
	m := newTestCommandHandlers(t).Map()
	if _, ok := m["/update-requirements"]; !ok {
		t.Error("Map missing /update-requirements")
	}
	if _, ok := m["/screen-resume"]; ok {
		t.Error("Map should not register /screen-resume (screening is @mention only)")
	}
}

// --- ScreenResume ---

// TestScreenResume_NoArgs_ACKsImmediately verifies the command always returns
// HTTP 200 and an ephemeral ACK, even when no arguments are provided. The
// actual usage-hint is sent asynchronously (response_url), which is a no-op
// here because ResponseURL is empty.
func TestScreenResume_NoArgs_ACKsImmediately(t *testing.T) {
	h := newTestCommandHandlers(t)
	rec := httptest.NewRecorder()
	h.ScreenResume(rec, SlashPayload{Text: ""})
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	body := ackBody(rec)
	if body["response_type"] != "ephemeral" {
		t.Errorf("response_type = %q, want ephemeral", body["response_type"])
	}
}

// --- UpdateRequirements synchronous validation ---

func TestUpdateRequirements_TooFewArgs_ReturnsUsage(t *testing.T) {
	h := newTestCommandHandlers(t)
	rec := httptest.NewRecorder()
	h.UpdateRequirements(rec, SlashPayload{Text: "backend"}) // only 1 field
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	body := ackBody(rec)
	if !strings.Contains(body["text"], "Usage") {
		t.Errorf("expected usage hint in response, got: %q", body["text"])
	}
}

func TestUpdateRequirements_MissingContent_ReturnsUsage(t *testing.T) {
	h := newTestCommandHandlers(t)
	rec := httptest.NewRecorder()
	h.UpdateRequirements(rec, SlashPayload{Text: "backend append"}) // only 2 fields
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	body := ackBody(rec)
	if !strings.Contains(body["text"], "Usage") {
		t.Errorf("expected usage hint in response, got: %q", body["text"])
	}
}

func TestUpdateRequirements_InvalidMode_ReturnsError(t *testing.T) {
	h := newTestCommandHandlers(t)
	rec := httptest.NewRecorder()
	h.UpdateRequirements(rec, SlashPayload{Text: "backend badmode some content"})
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	body := ackBody(rec)
	if !strings.Contains(strings.ToLower(body["text"]), "append") {
		t.Errorf("expected mode hint in response, got: %q", body["text"])
	}
}

// TestUpdateRequirements_ValidArgs_ACKsWithPreview verifies that valid arguments
// produce an immediate 200 ACK with "preview" in the text.
// A real requirements.Manager is provided, but the position is intentionally
// absent so the goroutine exits early via postResponseURL (no-op, empty URL).
func TestUpdateRequirements_ValidArgs_ACKsWithPreview(t *testing.T) {
	reqMgr := requirements.New(t.TempDir()) // empty dir → no positions
	log := logger.New("error", os.Stderr)
	h := NewCommandHandlers(nil, reqMgr, nil, nil, nil, newPendingStore(), log)

	rec := httptest.NewRecorder()
	h.UpdateRequirements(rec, SlashPayload{
		Text:        "nonexistent append some new requirement",
		ChannelID:   "C1",
		UserID:      "U1",
		ResponseURL: "", // empty → postResponseURL on error is a no-op
	})
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	body := ackBody(rec)
	if body["response_type"] != "ephemeral" {
		t.Errorf("response_type = %q, want ephemeral", body["response_type"])
	}
	if !strings.Contains(body["text"], "preview") {
		t.Errorf("expected 'preview' in ack text, got: %q", body["text"])
	}
}
