package slack

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/aakash/resume-screener/internal/position"
	"github.com/aakash/resume-screener/internal/requirements"
)

func setupMatcher(t *testing.T, positions []string, mapping map[string][]string) (*position.Matcher, string) {
	t.Helper()
	dir := t.TempDir()
	reqDir := filepath.Join(dir, "open-positions")
	_ = os.MkdirAll(reqDir, 0755)
	for _, p := range positions {
		d := filepath.Join(reqDir, p)
		_ = os.MkdirAll(d, 0755)
		_ = os.WriteFile(filepath.Join(d, "requirements.md"), []byte("# "+p), 0644)
	}
	mappingFile := filepath.Join(dir, "mapping.json")
	if mapping != nil {
		data, _ := json.Marshal(mapping)
		_ = os.WriteFile(mappingFile, data, 0644)
	}
	reqMgr := requirements.New(reqDir)
	return position.NewMatcher(mappingFile, reqMgr), mappingFile
}

func TestNormalizeRequest_ExplicitPosition(t *testing.T) {
	matcher, _ := setupMatcher(t, []string{"backend"}, nil)
	slackCtx := SlackContext{ChannelID: "C1", UserID: "U1"}

	result, err := NormalizeRequest([]byte("%PDF-stub"), "C1", "backend", slackCtx, matcher)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.AmbiguityRequired {
		t.Error("expected no ambiguity for explicit position")
	}
	if result.Request == nil || result.Request.Position != "backend" {
		t.Errorf("position = %q, want backend", result.Request.Position)
	}
}

func TestNormalizeRequest_ChannelMapped(t *testing.T) {
	matcher, _ := setupMatcher(t, []string{"devops"},
		map[string][]string{"C99": {"devops"}})
	slackCtx := SlackContext{ChannelID: "C99", UserID: "U1"}

	result, err := NormalizeRequest([]byte("%PDF-stub"), "C99", "", slackCtx, matcher)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.AmbiguityRequired {
		t.Error("expected no ambiguity for mapped channel")
	}
	if result.Request == nil || result.Request.Position != "devops" {
		t.Errorf("position = %q, want devops", result.Request.Position)
	}
}

func TestNormalizeRequest_UnmappedChannelReturnsAmbiguity(t *testing.T) {
	matcher, _ := setupMatcher(t, []string{"backend", "pm"}, nil)
	slackCtx := SlackContext{ChannelID: "CUNMAPPED", UserID: "U1"}

	result, err := NormalizeRequest([]byte("%PDF-stub"), "CUNMAPPED", "", slackCtx, matcher)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.AmbiguityRequired {
		t.Error("expected AmbiguityRequired=true for unmapped channel")
	}
	if len(result.AvailablePositions) == 0 {
		t.Error("AvailablePositions should list options")
	}
}

func TestNormalizeRequest_ExplicitOverridesChannel(t *testing.T) {
	matcher, _ := setupMatcher(t, []string{"backend", "pm"},
		map[string][]string{"C1": {"pm"}})
	slackCtx := SlackContext{ChannelID: "C1", UserID: "U1"}

	result, err := NormalizeRequest([]byte("%PDF-stub"), "C1", "backend", slackCtx, matcher)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Request == nil || result.Request.Position != "backend" {
		t.Errorf("position = %q, want backend (explicit should override channel)", result.Request.Position)
	}
}

func TestNormalizeRequest_SlackContextPreserved(t *testing.T) {
	matcher, _ := setupMatcher(t, []string{"backend"}, nil)
	slackCtx := SlackContext{ChannelID: "CXXX", ThreadTS: "1234.5678", UserID: "UXXX"}

	result, err := NormalizeRequest([]byte("%PDF-stub"), "CXXX", "backend", slackCtx, matcher)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SlackCtx.ThreadTS != "1234.5678" {
		t.Errorf("ThreadTS = %q, want 1234.5678", result.SlackCtx.ThreadTS)
	}
	if result.SlackCtx.UserID != "UXXX" {
		t.Errorf("UserID = %q, want UXXX", result.SlackCtx.UserID)
	}
}

func TestNormalizeMultiRequest_MultiplePositions(t *testing.T) {
	matcher, _ := setupMatcher(t, []string{"backend", "devops"},
		map[string][]string{"C1": {"backend", "devops"}})
	slackCtx := SlackContext{ChannelID: "C1", UserID: "U1"}

	norm, requests, err := NormalizeMultiRequest([]byte("%PDF-stub"), "C1", "", slackCtx, matcher)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if norm.AmbiguityRequired {
		t.Error("expected no ambiguity for mapped channel")
	}
	if len(requests) != 2 {
		t.Errorf("requests len = %d, want 2", len(requests))
	}
}
