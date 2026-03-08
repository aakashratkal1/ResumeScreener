package logger

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"time"
)

// Level represents a logging severity level.
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

func levelFromString(s string) Level {
	switch strings.ToLower(s) {
	case "debug":
		return DEBUG
	case "warn", "warning":
		return WARN
	case "error":
		return ERROR
	default:
		return INFO
	}
}

func (l Level) String() string {
	switch l {
	case DEBUG:
		return "debug"
	case WARN:
		return "warn"
	case ERROR:
		return "error"
	default:
		return "info"
	}
}

// Logger writes structured JSON log entries.
type Logger struct {
	level  Level
	out    io.Writer
	fields map[string]any
}

// New creates a Logger for the given minimum level, writing to out.
func New(levelStr string, out io.Writer) *Logger {
	return &Logger{
		level:  levelFromString(levelStr),
		out:    out,
		fields: map[string]any{},
	}
}

// NewDefault creates a Logger writing to stdout at the configured level.
func NewDefault(levelStr string) *Logger {
	return New(levelStr, os.Stdout)
}

// With returns a child Logger that always includes the given key-value pairs.
func (l *Logger) With(keysAndValues ...any) *Logger {
	child := &Logger{
		level:  l.level,
		out:    l.out,
		fields: copyFields(l.fields),
	}
	applyFields(child.fields, keysAndValues)
	return child
}

// Debug logs at DEBUG level.
func (l *Logger) Debug(msg string, keysAndValues ...any) { l.log(DEBUG, msg, keysAndValues) }

// Info logs at INFO level.
func (l *Logger) Info(msg string, keysAndValues ...any) { l.log(INFO, msg, keysAndValues) }

// Warn logs at WARN level.
func (l *Logger) Warn(msg string, keysAndValues ...any) { l.log(WARN, msg, keysAndValues) }

// Error logs at ERROR level.
func (l *Logger) Error(msg string, keysAndValues ...any) { l.log(ERROR, msg, keysAndValues) }

func (l *Logger) log(level Level, msg string, keysAndValues []any) {
	if level < l.level {
		return
	}
	entry := copyFields(l.fields)
	entry["timestamp"] = time.Now().UTC().Format(time.RFC3339Nano)
	entry["level"] = level.String()
	entry["message"] = msg
	applyFields(entry, keysAndValues)

	data, err := json.Marshal(entry)
	if err != nil {
		return
	}
	data = append(data, '\n')
	_, _ = l.out.Write(data)
}

func copyFields(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func applyFields(dst map[string]any, keysAndValues []any) {
	for i := 0; i+1 < len(keysAndValues); i += 2 {
		key, ok := keysAndValues[i].(string)
		if !ok {
			continue
		}
		dst[key] = keysAndValues[i+1]
	}
}
