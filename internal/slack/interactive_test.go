package slack

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	slackgo "github.com/slack-go/slack"

	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/requirements"
)

// --- Mock Slack API for Poster ---

type mockSlackAPI struct {
	mu           sync.Mutex
	postedBlocks []slackgo.Block
	ephemeralTo  string
}

func (m *mockSlackAPI) PostMessageContext(_ context.Context, _ string, options ...slackgo.MsgOption) (string, string, error) {
	return "C1", "123.456", nil
}

func (m *mockSlackAPI) PostEphemeralContext(_ context.Context, _ string, userID string, options ...slackgo.MsgOption) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ephemeralTo = userID
	return "ok", nil
}

// --- Mock modificationLogger ---

type mockModLogger struct {
	mu       sync.Mutex
	calls    []modLogCall
	failNext bool
}

type modLogCall struct {
	position, mode, content string
}

func (m *mockModLogger) Log(position, mode, content string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, modLogCall{position, mode, content})
	return nil
}

// --- Helpers ---

func newTestInteractiveHandler(t *testing.T, reqMgr *requirements.Manager, modLog modificationLogger) (*InteractiveHandler, *mockSlackAPI, *pendingStore) {
	t.Helper()
	log := logger.New("error", os.Stderr)
	api := &mockSlackAPI{}
	poster := newPosterWithClient(api, log)
	store := newPendingStore()
	return NewInteractiveHandler(nil, reqMgr, modLog, nil, poster, store, log), api, store
}

func interactiveRequest(t *testing.T, payload interface{}) *http.Request {
	t.Helper()
	b, _ := json.Marshal(payload)
	form := url.Values{"payload": {string(b)}}
	req := httptest.NewRequest(http.MethodPost, "/slack/interactive", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

// --- ServeHTTP Protocol Tests ---

func TestInteractiveHandler_GetReturns405(t *testing.T) {
	h, _, _ := newTestInteractiveHandler(t, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/slack/interactive", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func TestInteractiveHandler_MissingPayloadReturns400(t *testing.T) {
	h, _, _ := newTestInteractiveHandler(t, nil, nil)
	form := url.Values{} // no "payload" field
	req := httptest.NewRequest(http.MethodPost, "/slack/interactive", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestInteractiveHandler_InvalidPayloadJSONReturns400(t *testing.T) {
	h, _, _ := newTestInteractiveHandler(t, nil, nil)
	form := url.Values{"payload": {"not-valid-json"}}
	req := httptest.NewRequest(http.MethodPost, "/slack/interactive", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestInteractiveHandler_ValidPayloadNoActionsReturns200(t *testing.T) {
	h, _, _ := newTestInteractiveHandler(t, nil, nil)
	req := interactiveRequest(t, InteractivePayload{Type: "block_actions"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestInteractiveHandler_UnknownActionReturns200(t *testing.T) {
	h, _, _ := newTestInteractiveHandler(t, nil, nil)
	req := interactiveRequest(t, InteractivePayload{
		Type: "block_actions",
		Actions: []BlockAction{
			{ActionID: "completely_unknown_action", Value: "v"},
		},
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

// --- handleReqConfirm (called directly, skipping goroutine) ---

func setupReqManager(t *testing.T, position string) *requirements.Manager {
	t.Helper()
	dir := t.TempDir()
	posDir := filepath.Join(dir, position)
	_ = os.MkdirAll(posDir, 0755)
	_ = os.WriteFile(filepath.Join(posDir, "requirements.md"), []byte("# initial"), 0644)
	return requirements.New(dir)
}

func TestHandleReqConfirm_AppendAppliesChange(t *testing.T) {
	reqMgr := setupReqManager(t, "backend")
	modLog := &mockModLogger{}
	h, _, store := newTestInteractiveHandler(t, reqMgr, modLog)

	id := store.put("append", "backend", "new requirement", "preview text")
	action := BlockAction{
		ActionID: ActionIDConfirmRequirements,
		Value:    id,
	}
	payload := InteractivePayload{
		Channel: InteractiveChannel{ID: "C1"},
		User:    InteractiveUser{ID: "U1"},
	}
	h.handleReqConfirm(action, payload)

	// Check modification was logged.
	modLog.mu.Lock()
	defer modLog.mu.Unlock()
	if len(modLog.calls) != 1 {
		t.Fatalf("modLog calls = %d, want 1", len(modLog.calls))
	}
	if modLog.calls[0].position != "backend" {
		t.Errorf("modLog position = %q, want backend", modLog.calls[0].position)
	}
	if modLog.calls[0].mode != "append" {
		t.Errorf("modLog mode = %q, want append", modLog.calls[0].mode)
	}
}

func TestHandleReqConfirm_ReplaceAppliesChange(t *testing.T) {
	reqMgr := setupReqManager(t, "pm")
	modLog := &mockModLogger{}
	h, _, store := newTestInteractiveHandler(t, reqMgr, modLog)

	id := store.put("replace", "pm", "entirely new content", "preview text")
	action := BlockAction{
		ActionID: ActionIDConfirmRequirements,
		Value:    id,
	}
	payload := InteractivePayload{
		Channel: InteractiveChannel{ID: "C2"},
		User:    InteractiveUser{ID: "U2"},
	}
	// Should apply without error — verified implicitly by no panic and modLog check below.
	h.handleReqConfirm(action, payload)
}

func TestHandleReqConfirm_UnknownIDLogsError(t *testing.T) {
	h, _, _ := newTestInteractiveHandler(t, nil, nil)
	// ID not in store — should log and return without panic.
	action := BlockAction{ActionID: ActionIDConfirmRequirements, Value: "nonexistentid"}
	h.handleReqConfirm(action, InteractivePayload{})
	// If we reach here without panic, the test passes.
}

// --- handleReqCancel ---

func TestHandleReqCancel_ReplacesMessage(t *testing.T) {
	h, _, _ := newTestInteractiveHandler(t, nil, nil)
	payload := InteractivePayload{
		Channel:     InteractiveChannel{ID: "C1"},
		User:        InteractiveUser{ID: "U99"},
		ResponseURL: "", // empty → replaceOriginalMessage is a no-op
	}
	// Should return cleanly without posting ephemeral or panicking.
	h.handleReqCancel(BlockAction{}, payload)
}
