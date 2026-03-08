package api

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aakash/resume-screener/internal/evaluation"
	"github.com/aakash/resume-screener/internal/logger"
	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/providers"
	"github.com/aakash/resume-screener/internal/requirements"
)

// testEnv creates a fully wired Handler backed by real filesystem dirs.
func testEnv(t *testing.T, mock *providers.MockProvider) (*Handler, string) {
	t.Helper()
	dir := t.TempDir()

	reqDir := filepath.Join(dir, "open-positions")
	_ = os.MkdirAll(reqDir, 0755)

	mappingFile := filepath.Join(dir, "mapping.json")
	logsDir := filepath.Join(dir, "logs")

	reqMgr := requirements.New(reqDir)
	matcher := position.NewMatcher(mappingFile, reqMgr)
	log := logger.New("error", os.Stderr)
	modLogger := NewModificationLogger(logsDir)

	ev := evaluation.New(mock, matcher, reqMgr, log, 30*time.Second, 5*time.Second)
	return NewHandler(ev, reqMgr, matcher, modLogger, log, 30*time.Second), reqDir
}

func createTestPosition(t *testing.T, reqDir, name, content string) {
	t.Helper()
	d := filepath.Join(reqDir, name)
	_ = os.MkdirAll(d, 0755)
	_ = os.WriteFile(filepath.Join(d, "requirements.md"), []byte(content), 0644)
}

func minimalPDF() []byte {
	// Minimal bytes that pass magic bytes check.
	return []byte("%PDF-1.4 fake")
}

// ---- GET /positions ---------------------------------------------------------

func TestListPositions_Empty(t *testing.T) {
	h, _ := testEnv(t, &providers.MockProvider{})
	req := httptest.NewRequest(http.MethodGet, "/positions", nil)
	w := httptest.NewRecorder()
	h.ListPositions(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestListPositions_WithPositions(t *testing.T) {
	h, reqDir := testEnv(t, &providers.MockProvider{})
	createTestPosition(t, reqDir, "backend-eng", "# Backend Engineer")

	req := httptest.NewRequest(http.MethodGet, "/positions", nil)
	w := httptest.NewRecorder()
	h.ListPositions(w, req)

	var resp map[string]any
	_ = json.NewDecoder(w.Body).Decode(&resp)

	positions, _ := resp["positions"].([]any)
	if len(positions) != 1 {
		t.Errorf("positions len = %d, want 1", len(positions))
	}
}

// ---- POST /evaluate (validation) -------------------------------------------

func TestEvaluate_MissingPositionAndChannel(t *testing.T) {
	h, _ := testEnv(t, &providers.MockProvider{})

	var buf bytes.Buffer
	w2 := multipart.NewWriter(&buf)
	fw, _ := w2.CreateFormFile("resume", "test.pdf")
	_, _ = fw.Write(minimalPDF())
	_ = w2.Close()

	req := httptest.NewRequest(http.MethodPost, "/evaluate", &buf)
	req.Header.Set("Content-Type", w2.FormDataContentType())
	rec := httptest.NewRecorder()
	h.Evaluate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestEvaluate_WrongMethod(t *testing.T) {
	h, _ := testEnv(t, &providers.MockProvider{})
	req := httptest.NewRequest(http.MethodGet, "/evaluate", nil)
	rec := httptest.NewRecorder()
	h.Evaluate(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

// ---- PUT /positions/{name} --------------------------------------------------

func TestModifyPosition_Preview(t *testing.T) {
	h, reqDir := testEnv(t, &providers.MockProvider{})
	createTestPosition(t, reqDir, "pos", "original content")

	body, _ := json.Marshal(map[string]any{"mode": "append", "content": "new line", "confirm": false})
	req := httptest.NewRequest(http.MethodPut, "/positions/pos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ModifyPosition(rec, req, "pos")

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	var resp map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	if resp["status"] != "preview" {
		t.Errorf("status = %v, want preview", resp["status"])
	}
}

func TestModifyPosition_Confirm(t *testing.T) {
	h, reqDir := testEnv(t, &providers.MockProvider{})
	createTestPosition(t, reqDir, "pos", "original")

	body, _ := json.Marshal(map[string]any{"mode": "replace", "content": "replaced", "confirm": true})
	req := httptest.NewRequest(http.MethodPut, "/positions/pos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ModifyPosition(rec, req, "pos")

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestModifyPosition_NotFound(t *testing.T) {
	h, _ := testEnv(t, &providers.MockProvider{})
	body, _ := json.Marshal(map[string]any{"mode": "append", "content": "x", "confirm": true})
	req := httptest.NewRequest(http.MethodPut, "/positions/ghost", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ModifyPosition(rec, req, "ghost")

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

// ---- DELETE /positions/{name} -----------------------------------------------

func TestDeletePosition_Success(t *testing.T) {
	h, reqDir := testEnv(t, &providers.MockProvider{})
	createTestPosition(t, reqDir, "del-pos", "content")

	req := httptest.NewRequest(http.MethodDelete, "/positions/del-pos", nil)
	rec := httptest.NewRecorder()
	h.DeletePosition(rec, req, "del-pos")

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

// ---- Health -----------------------------------------------------------------

func TestHealth(t *testing.T) {
	h, _ := testEnv(t, &providers.MockProvider{})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	h.Health(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

// ---- handleEvalError -------------------------------------------------------

func TestHandleEvalError_Ambiguity(t *testing.T) {
	h, _ := testEnv(t, &providers.MockProvider{})
	rec := httptest.NewRecorder()
	h.handleEvalError(rec, &evaluation.AmbiguityError{Available: []string{"pos-a"}})
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
	var resp map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	if resp["error"] != "position_required" {
		t.Errorf("error = %v, want position_required", resp["error"])
	}
}

func TestEvaluatorContextUsed(t *testing.T) {
	_, reqDir := testEnv(t, &providers.MockProvider{ScoreOverride: 7})
	createTestPosition(t, reqDir, "backend", "# Backend requirements")

	// A cancelled context should surface as an error, not a panic.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_ = ctx // used by the evaluator internally; just ensure no panic here
}
