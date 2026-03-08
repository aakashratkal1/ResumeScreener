package position

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/aakash/resume-screener/internal/requirements"
)

// ChannelMapping is the in-memory representation of channel-position-mapping.json.
// Format: { "CHANNEL_ID": ["position-a", "position-b"] }
type ChannelMapping map[string][]string

// Matcher resolves which positions a resume should be evaluated against.
type Matcher struct {
	mappingFile string
	reqManager  *requirements.Manager
}

// NewMatcher creates a Matcher that reads from mappingFile and validates
// position existence via reqManager.
func NewMatcher(mappingFile string, reqManager *requirements.Manager) *Matcher {
	return &Matcher{mappingFile: mappingFile, reqManager: reqManager}
}

// ResolveResult is the output of a Resolve call.
type ResolveResult struct {
	Positions []string
	// AmbiguityRequired is true when neither position nor channel_id was
	// supplied, or when the channel was unmapped. The caller should ask the
	// user to specify a position.
	AmbiguityRequired bool
	// Available is populated when AmbiguityRequired is true so the caller
	// can present a list of choices.
	Available []string
}

// Resolve determines which positions to evaluate against given an optional
// explicit position name and an optional Slack channel ID.
//
// Precedence:
//  1. If position is non-empty → use it directly (validated against requirements store).
//  2. If channelID is non-empty → look up mapping file.
//  3. If neither → return AmbiguityRequired with full position list.
func (m *Matcher) Resolve(position, channelID string) (*ResolveResult, error) {
	// --- Explicit position takes precedence ---
	if position != "" {
		if !m.reqManager.Exists(position) {
			available, _ := m.listPositionNames()
			return nil, &UnknownPositionError{Name: position, Available: available}
		}
		return &ResolveResult{Positions: []string{position}}, nil
	}

	// --- Channel-based lookup ---
	if channelID != "" {
		mapping, err := m.loadMapping()
		if err != nil {
			return nil, err
		}
		positions, ok := mapping[channelID]
		if !ok || len(positions) == 0 {
			available, _ := m.listPositionNames()
			return &ResolveResult{AmbiguityRequired: true, Available: available}, nil
		}
		// Validate each mapped position still exists.
		var valid []string
		for _, p := range positions {
			if m.reqManager.Exists(p) {
				valid = append(valid, p)
			}
		}
		if len(valid) == 0 {
			available, _ := m.listPositionNames()
			return &ResolveResult{AmbiguityRequired: true, Available: available}, nil
		}
		return &ResolveResult{Positions: valid}, nil
	}

	// --- Neither supplied ---
	available, _ := m.listPositionNames()
	return &ResolveResult{AmbiguityRequired: true, Available: available}, nil
}

// LoadMapping reads and parses the channel-position-mapping.json file.
// The file is read fresh on every call (no caching).
func (m *Matcher) loadMapping() (ChannelMapping, error) {
	data, err := os.ReadFile(m.mappingFile)
	if err != nil {
		if os.IsNotExist(err) {
			// Missing mapping file is not fatal; treat as empty mapping.
			return ChannelMapping{}, nil
		}
		return nil, fmt.Errorf("reading channel mapping file %q: %w", m.mappingFile, err)
	}

	var mapping ChannelMapping
	if err := json.Unmarshal(data, &mapping); err != nil {
		return nil, fmt.Errorf("parsing channel mapping file %q: %w", m.mappingFile, err)
	}
	return mapping, nil
}

// LoadMapping exposes the mapping for inspection (e.g. by the DELETE handler).
func (m *Matcher) LoadMapping() (ChannelMapping, error) {
	return m.loadMapping()
}

// listPositionNames returns all known position names from the requirements store.
func (m *Matcher) listPositionNames() ([]string, error) {
	positions, err := m.reqManager.List()
	if err != nil {
		return nil, err
	}
	names := make([]string, len(positions))
	for i, p := range positions {
		names[i] = p.Name
	}
	return names, nil
}

// UnknownPositionError is returned when a requested position does not exist.
type UnknownPositionError struct {
	Name      string
	Available []string
}

func (e *UnknownPositionError) Error() string {
	return fmt.Sprintf("position %q not found", e.Name)
}
