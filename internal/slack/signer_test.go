package slack

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/aakash/resume-screener/internal/logger"
)

const testSecret = "test-signing-secret"

func testLog() *logger.Logger { return logger.New("error", os.Stderr) }

// makeSignature computes a valid Slack signature for the given body.
func makeSignature(secret, ts string, body []byte) string {
	base := fmt.Sprintf("v0:%s:%s", ts, string(body))
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(base))
	return fmt.Sprintf("v0=%x", mac.Sum(nil))
}

func freshTS() string {
	return strconv.FormatInt(time.Now().Unix(), 10)
}

func TestSignatureMiddleware_ValidRequest(t *testing.T) {
	body := []byte(`{"type":"event_callback"}`)
	ts := freshTS()
	sig := makeSignature(testSecret, ts, body)

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		// Verify body is still readable downstream.
		buf := new(bytes.Buffer)
		buf.ReadFrom(r.Body)
		if buf.String() != string(body) {
			t.Errorf("body mismatch: got %q, want %q", buf.String(), string(body))
		}
	})

	req := httptest.NewRequest(http.MethodPost, "/slack/events", bytes.NewReader(body))
	req.Header.Set(slackTimestampHeader, ts)
	req.Header.Set(slackSignatureHeader, sig)
	rec := httptest.NewRecorder()

	SignatureMiddleware(testSecret, next, testLog()).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if !called {
		t.Error("next handler was not called")
	}
}

func TestSignatureMiddleware_MissingHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/slack/events", bytes.NewReader([]byte("body")))
	rec := httptest.NewRecorder()
	SignatureMiddleware(testSecret, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("next should not be called")
	}), testLog()).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestSignatureMiddleware_StaleTimestamp(t *testing.T) {
	body := []byte("body")
	stale := strconv.FormatInt(time.Now().Unix()-400, 10) // >5 min ago
	sig := makeSignature(testSecret, stale, body)

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set(slackTimestampHeader, stale)
	req.Header.Set(slackSignatureHeader, sig)
	rec := httptest.NewRecorder()

	SignatureMiddleware(testSecret, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("next should not be called")
	}), testLog()).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestSignatureMiddleware_InvalidSignature(t *testing.T) {
	body := []byte("body")
	ts := freshTS()

	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.Header.Set(slackTimestampHeader, ts)
	req.Header.Set(slackSignatureHeader, "v0=badhash")
	rec := httptest.NewRecorder()

	SignatureMiddleware(testSecret, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("next should not be called")
	}), testLog()).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestSignatureMiddleware_GETRequest_Returns200WithoutCallingHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/slack/events", nil)
	rec := httptest.NewRecorder()
	SignatureMiddleware(testSecret, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for Slackbot health-check GET")
	}), testLog()).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestSignatureMiddleware_URLVerificationBypassesSignatureCheck(t *testing.T) {
	// url_verification requests must reach the handler even when the
	// signature headers are missing or wrong — this is the initial Slack
	// handshake performed before a signing secret is fully configured.
	body := []byte(`{"type":"url_verification","challenge":"xyz789"}`)

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	// No signature headers at all — should still pass for url_verification.
	req := httptest.NewRequest(http.MethodPost, "/slack/events", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	SignatureMiddleware(testSecret, next, testLog()).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 for url_verification bypass", rec.Code)
	}
	if !called {
		t.Error("next handler was not called for url_verification")
	}
}

func TestVerifySignature_Valid(t *testing.T) {
	body := []byte("hello")
	ts := freshTS()
	sig := makeSignature(testSecret, ts, body)
	if err := VerifySignature(testSecret, ts, sig, body); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestVerifySignature_StaleTimestamp(t *testing.T) {
	body := []byte("hello")
	ts := strconv.FormatInt(time.Now().Unix()-400, 10)
	sig := makeSignature(testSecret, ts, body)
	if err := VerifySignature(testSecret, ts, sig, body); err == nil {
		t.Error("expected error for stale timestamp")
	}
}

func TestVerifySignature_WrongSecret(t *testing.T) {
	body := []byte("hello")
	ts := freshTS()
	sig := makeSignature("wrong-secret", ts, body)
	if err := VerifySignature(testSecret, ts, sig, body); err == nil {
		t.Error("expected error for wrong secret")
	}
}
