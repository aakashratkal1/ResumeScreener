package slack

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

const pendingTTL = 30 * time.Minute

type pendingUpdate struct {
	mode, posName, content, previewText string
	at                                  time.Time
}

type pendingStore struct {
	mu      sync.Mutex
	entries map[string]pendingUpdate
}

func newPendingStore() *pendingStore {
	return &pendingStore{entries: make(map[string]pendingUpdate)}
}

// put stores a pending requirements update and returns a short random ID safe
// to place in a Slack button value field (16 hex chars, well under the 2000-char limit).
func (s *pendingStore) put(mode, posName, content, previewText string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	id := hex.EncodeToString(b)

	s.mu.Lock()
	defer s.mu.Unlock()
	// Sweep expired entries opportunistically on each write.
	cutoff := time.Now().Add(-pendingTTL)
	for k, u := range s.entries {
		if u.at.Before(cutoff) {
			delete(s.entries, k)
		}
	}
	s.entries[id] = pendingUpdate{mode: mode, posName: posName, content: content, previewText: previewText, at: time.Now()}
	return id
}

// take retrieves and removes the pending update for id. Returns false when the
// id is unknown (expired after 30 min or already consumed).
func (s *pendingStore) take(id string) (pendingUpdate, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.entries[id]
	if ok {
		delete(s.entries, id)
	}
	return u, ok
}
