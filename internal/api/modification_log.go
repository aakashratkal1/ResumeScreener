package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ModificationLogger appends audit entries to logs/modifications/YYYY-MM-DD.jsonl.
type ModificationLogger struct {
	logsDir string
}

// NewModificationLogger creates a logger writing to <logsDir>/modifications/.
func NewModificationLogger(logsDir string) *ModificationLogger {
	return &ModificationLogger{logsDir: logsDir}
}

type modificationEntry struct {
	Timestamp  string `json:"timestamp"`
	Position   string `json:"position"`
	Mode       string `json:"mode"`
	Content    string `json:"content"`
	Status     string `json:"status"`
}

// Log writes a single modification entry to the daily log file.
func (l *ModificationLogger) Log(position, mode, content string) error {
	dir := filepath.Join(l.logsDir, "modifications")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating modification log directory: %w", err)
	}

	date := time.Now().UTC().Format("2006-01-02")
	logPath := filepath.Join(dir, date+".jsonl")

	entry := modificationEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Position:  position,
		Mode:      mode,
		Content:   content,
		Status:    "success",
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshaling log entry: %w", err)
	}

	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("opening modification log: %w", err)
	}
	defer f.Close()

	_, err = fmt.Fprintf(f, "%s\n", data)
	return err
}
