package position

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/aakash/resume-screener/internal/requirements"
)

func setup(t *testing.T, positions []string) (*Matcher, string) {
	t.Helper()
	dir := t.TempDir()

	reqDir := filepath.Join(dir, "open-positions")
	_ = os.MkdirAll(reqDir, 0755)

	for _, p := range positions {
		pDir := filepath.Join(reqDir, p)
		_ = os.MkdirAll(pDir, 0755)
		_ = os.WriteFile(filepath.Join(pDir, "requirements.md"), []byte("# "+p), 0644)
	}

	mappingFile := filepath.Join(dir, "mapping.json")
	reqMgr := requirements.New(reqDir)
	return NewMatcher(mappingFile, reqMgr), mappingFile
}

func writeMapping(t *testing.T, file string, m map[string][]string) {
	t.Helper()
	data, _ := json.Marshal(m)
	_ = os.WriteFile(file, data, 0644)
}

func TestResolve_ExplicitPosition(t *testing.T) {
	m, _ := setup(t, []string{"backend-eng", "pm"})

	res, err := m.Resolve("backend-eng", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Positions) != 1 || res.Positions[0] != "backend-eng" {
		t.Errorf("Positions = %v, want [backend-eng]", res.Positions)
	}
}

func TestResolve_ExplicitPosition_NotFound(t *testing.T) {
	m, _ := setup(t, []string{"backend-eng"})
	_, err := m.Resolve("ghost", "")
	if err == nil {
		t.Error("expected error for unknown position")
	}
}

func TestResolve_ChannelID(t *testing.T) {
	m, mappingFile := setup(t, []string{"backend-eng", "devops"})
	writeMapping(t, mappingFile, map[string][]string{
		"C123": {"backend-eng", "devops"},
	})

	res, err := m.Resolve("", "C123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Positions) != 2 {
		t.Errorf("Positions len = %d, want 2", len(res.Positions))
	}
}

func TestResolve_ChannelID_UnmappedReturnsAmbiguity(t *testing.T) {
	m, mappingFile := setup(t, []string{"backend-eng"})
	writeMapping(t, mappingFile, map[string][]string{"C999": {"backend-eng"}})

	res, err := m.Resolve("", "C000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.AmbiguityRequired {
		t.Error("expected AmbiguityRequired=true for unmapped channel")
	}
}

func TestResolve_ExplicitTakesPrecedence(t *testing.T) {
	m, mappingFile := setup(t, []string{"backend-eng", "pm"})
	writeMapping(t, mappingFile, map[string][]string{"C123": {"pm"}})

	res, err := m.Resolve("backend-eng", "C123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Positions) != 1 || res.Positions[0] != "backend-eng" {
		t.Errorf("explicit position not honoured: %v", res.Positions)
	}
}

func TestResolve_NeitherReturnsAmbiguity(t *testing.T) {
	m, _ := setup(t, []string{"backend-eng"})
	res, err := m.Resolve("", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.AmbiguityRequired {
		t.Error("expected AmbiguityRequired=true when neither position nor channel_id supplied")
	}
}

func TestResolve_MissingMappingFile(t *testing.T) {
	m, _ := setup(t, []string{"backend-eng"})
	// mappingFile was never written — should return ambiguity (empty mapping), not error.
	res, err := m.Resolve("", "C123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.AmbiguityRequired {
		t.Error("expected AmbiguityRequired for missing mapping file")
	}
}
