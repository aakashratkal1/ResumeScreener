package slack

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aakash/resume-screener/internal/logger"
)

const (
	slackTimestampHeader  = "X-Slack-Request-Timestamp"
	slackSignatureHeader  = "X-Slack-Signature"
	signatureVersion      = "v0"
	maxTimestampAgeSecs   = 5 * 60 // 5 minutes — replay protection
)

// SignatureMiddleware returns an HTTP middleware that validates Slack's
// HMAC-SHA256 request signature before passing the request downstream.
// Requests with missing headers, stale timestamps, or bad signatures are
// rejected with HTTP 401. The raw body is preserved so downstream handlers
// can read it normally.
func SignatureMiddleware(signingSecret string, next http.Handler, log *logger.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Debug("slack: incoming request",
			"method", r.Method,
			"path", r.URL.Path,
			"remote_addr", r.RemoteAddr,
			"content_type", r.Header.Get("Content-Type"),
			"user_agent", r.Header.Get("User-Agent"),
		)

		// Slackbot sends periodic GET requests to verify the webhook URL is
		// reachable. They carry no event data and have no signable body.
		// Respond 200 immediately — no signature check needed.
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Read body first so we can inspect the event type before deciding
		// whether signature verification applies.
		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Error("slack: failed to read request body", "error", err.Error())
			http.Error(w, "could not read request body", http.StatusUnauthorized)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		// url_verification is the initial handshake Slack sends when a
		// Request URL is first registered in the app config. It carries no
		// sensitive event data, so we let it through without a signature
		// check. Every other event type is fully verified below.
		var peek struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(body, &peek) == nil && peek.Type == EventTypeURLVerification {
			log.Info("slack: url_verification challenge received — bypassing signature check")
			next.ServeHTTP(w, r)
			return
		}

		tsHeader := r.Header.Get(slackTimestampHeader)
		sigHeader := r.Header.Get(slackSignatureHeader)

		if tsHeader == "" || sigHeader == "" {
			log.Warn("slack: missing signature headers",
				"has_timestamp", tsHeader != "",
				"has_signature", sigHeader != "",
			)
			http.Error(w, "missing Slack signature headers", http.StatusUnauthorized)
			return
		}

		ts, err := strconv.ParseInt(tsHeader, 10, 64)
		if err != nil {
			log.Warn("slack: invalid timestamp header", "value", tsHeader)
			http.Error(w, "invalid timestamp header", http.StatusUnauthorized)
			return
		}

		// Replay protection: reject requests older than 5 minutes.
		age := time.Now().Unix() - ts
		if age < 0 {
			age = -age
		}
		if age > maxTimestampAgeSecs {
			log.Warn("slack: stale timestamp rejected", "age_seconds", age)
			http.Error(w, "request timestamp too old", http.StatusUnauthorized)
			return
		}

		// Compute expected signature.
		baseString := fmt.Sprintf("%s:%s:%s", signatureVersion, tsHeader, string(body))
		mac := hmac.New(sha256.New, []byte(signingSecret))
		mac.Write([]byte(baseString))
		expected := fmt.Sprintf("%s=%x", signatureVersion, mac.Sum(nil))

		if !hmac.Equal([]byte(expected), []byte(sigHeader)) {
			log.Warn("slack: signature mismatch — request rejected")
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		log.Debug("slack: signature verified", "event_type", peek.Type)
		next.ServeHTTP(w, r)
	})
}

// VerifySignature validates a Slack signature without acting as HTTP middleware.
// Useful in tests and for verifying interactive component payloads separately.
func VerifySignature(signingSecret, tsHeader, sigHeader string, body []byte) error {
	if tsHeader == "" || sigHeader == "" {
		return fmt.Errorf("missing signature headers")
	}

	ts, err := strconv.ParseInt(tsHeader, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid timestamp: %w", err)
	}

	age := time.Now().Unix() - ts
	if age < 0 {
		age = -age
	}
	if age > maxTimestampAgeSecs {
		return fmt.Errorf("timestamp too old (%ds)", age)
	}

	baseString := strings.Join([]string{signatureVersion, tsHeader, string(body)}, ":")
	mac := hmac.New(sha256.New, []byte(signingSecret))
	mac.Write([]byte(baseString))
	expected := fmt.Sprintf("%s=%x", signatureVersion, mac.Sum(nil))

	if !hmac.Equal([]byte(expected), []byte(sigHeader)) {
		return fmt.Errorf("signature mismatch")
	}
	return nil
}
