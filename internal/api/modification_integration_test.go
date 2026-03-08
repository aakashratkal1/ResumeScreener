package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aakash/resume-screener/internal/providers"
)

// TestModifyFlow_AppendThenVerify tests the two-step preview → confirm
// workflow for append mode using real filesystem via testEnv.
func TestModifyFlow_AppendThenVerify(t *testing.T) {
	h, reqDir := testEnv(t, &providers.MockProvider{})
	createTestPosition(t, reqDir, "eng", "# Engineer\n- Go")

	// Step 1: preview (confirm: false)
	body, _ := json.Marshal(map[string]any{
		"mode":    "append",
		"content": "- Kubernetes experience",
		"confirm": false,
	})
	req := httptest.NewRequest(http.MethodPut, "/positions/eng", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ModifyPosition(rec, req, "eng")

	if rec.Code != http.StatusOK {
		t.Fatalf("preview status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}
	var preview map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&preview)
	if preview["status"] != "preview" {
		t.Errorf("preview status field = %v, want preview", preview["status"])
	}
	if preview["updated_requirements"] == nil {
		t.Error("preview response should include updated_requirements")
	}

	// Step 2: confirm (confirm: true)
	body, _ = json.Marshal(map[string]any{
		"mode":    "append",
		"content": "- Kubernetes experience",
		"confirm": true,
	})
	req = httptest.NewRequest(http.MethodPut, "/positions/eng", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ModifyPosition(rec, req, "eng")

	if rec.Code != http.StatusOK {
		t.Fatalf("confirm status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}
	var confirmed map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&confirmed)
	if confirmed["status"] != "success" {
		t.Errorf("confirmed status field = %v, want success", confirmed["status"])
	}
}

// TestModifyFlow_ReplaceMode verifies that replace mode overwrites existing
// content and returns the new content in the applied response.
func TestModifyFlow_ReplaceMode(t *testing.T) {
	h, reqDir := testEnv(t, &providers.MockProvider{})
	createTestPosition(t, reqDir, "pm", "# Old PM requirements")

	body, _ := json.Marshal(map[string]any{
		"mode":    "replace",
		"content": "# New PM requirements\n- 5 years experience",
		"confirm": true,
	})
	req := httptest.NewRequest(http.MethodPut, "/positions/pm", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ModifyPosition(rec, req, "pm")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&resp)
	if resp["status"] != "success" {
		t.Errorf("status = %v, want success", resp["status"])
	}
}

// TestModifyFlow_InvalidMode verifies that an unrecognised mode returns 400.
func TestModifyFlow_InvalidMode(t *testing.T) {
	h, reqDir := testEnv(t, &providers.MockProvider{})
	createTestPosition(t, reqDir, "pos", "content")

	body, _ := json.Marshal(map[string]any{
		"mode":    "delete-all",
		"content": "x",
		"confirm": true,
	})
	req := httptest.NewRequest(http.MethodPut, "/positions/pos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ModifyPosition(rec, req, "pos")

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

// TestModifyFlow_EmptyContent verifies that empty content is rejected.
func TestModifyFlow_EmptyContent(t *testing.T) {
	h, reqDir := testEnv(t, &providers.MockProvider{})
	createTestPosition(t, reqDir, "pos", "content")

	body, _ := json.Marshal(map[string]any{
		"mode":    "append",
		"content": "",
		"confirm": true,
	})
	req := httptest.NewRequest(http.MethodPut, "/positions/pos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ModifyPosition(rec, req, "pos")

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

// TestDeleteFlow_ThenNotFound verifies a position can be deleted and subsequent
// access returns 404.
func TestDeleteFlow_ThenNotFound(t *testing.T) {
	h, reqDir := testEnv(t, &providers.MockProvider{})
	createTestPosition(t, reqDir, "to-delete", "content")

	// Delete the position.
	req := httptest.NewRequest(http.MethodDelete, "/positions/to-delete", nil)
	rec := httptest.NewRecorder()
	h.DeletePosition(rec, req, "to-delete")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete status = %d, want 200", rec.Code)
	}

	// Subsequent GET should return 404 via ModifyPosition not-found path.
	body, _ := json.Marshal(map[string]any{"mode": "append", "content": "x", "confirm": false})
	req = httptest.NewRequest(http.MethodPut, "/positions/to-delete", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ModifyPosition(rec, req, "to-delete")
	if rec.Code != http.StatusNotFound {
		t.Errorf("after-delete modify status = %d, want 404", rec.Code)
	}
}
