package requirements

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const requirementsFile = "requirements.md"

// Position holds a position name and its requirements content.
type Position struct {
	Name         string
	Requirements string
	LastModified time.Time
}

// Manager reads and writes position requirements from the filesystem.
type Manager struct {
	baseDir string
}

// New creates a Manager rooted at baseDir (e.g. "./open-positions").
func New(baseDir string) *Manager {
	return &Manager{baseDir: baseDir}
}

// List returns all positions found under baseDir.
// Each sub-directory containing a requirements.md is treated as a position.
func (m *Manager) List() ([]Position, error) {
	entries, err := os.ReadDir(m.baseDir)
	if err != nil {
		return nil, fmt.Errorf("reading positions directory: %w", err)
	}

	var positions []Position
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		pos, err := m.Get(name)
		if err != nil {
			// Skip directories without a requirements.md.
			continue
		}
		positions = append(positions, *pos)
	}
	return positions, nil
}

// Get reads the requirements for a single position.
// Returns an error if the position directory or requirements.md does not exist.
func (m *Manager) Get(name string) (*Position, error) {
	if err := validateName(name); err != nil {
		return nil, err
	}

	reqPath := m.requirementsPath(name)
	info, err := os.Stat(reqPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &NotFoundError{Name: name}
		}
		return nil, fmt.Errorf("stat requirements file for %q: %w", name, err)
	}

	data, err := os.ReadFile(reqPath)
	if err != nil {
		return nil, fmt.Errorf("reading requirements for %q: %w", name, err)
	}

	return &Position{
		Name:         name,
		Requirements: string(data),
		LastModified: info.ModTime(),
	}, nil
}

// Exists reports whether a position directory with requirements.md exists.
func (m *Manager) Exists(name string) bool {
	_, err := m.Get(name)
	return err == nil
}

// Create creates a new position directory and writes the given requirements.
// Returns an error if the position already exists.
func (m *Manager) Create(name, requirements string) error {
	if err := validateName(name); err != nil {
		return err
	}
	dir := m.positionDir(name)
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("position %q already exists", name)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating position directory for %q: %w", name, err)
	}
	return m.writeRequirements(name, requirements)
}

// Append adds content to the end of an existing requirements file.
func (m *Manager) Append(name, content string) error {
	pos, err := m.Get(name)
	if err != nil {
		return err
	}
	updated := strings.TrimRight(pos.Requirements, "\n") + "\n" + content
	return m.writeRequirements(name, updated)
}

// Replace overwrites the entire requirements file with new content.
func (m *Manager) Replace(name, content string) error {
	if err := validateName(name); err != nil {
		return err
	}
	if !m.Exists(name) {
		return &NotFoundError{Name: name}
	}
	return m.writeRequirements(name, content)
}

// Delete removes a position directory and all its contents.
func (m *Manager) Delete(name string) error {
	if err := validateName(name); err != nil {
		return err
	}
	dir := m.positionDir(name)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return &NotFoundError{Name: name}
	}
	return os.RemoveAll(dir)
}

// ---- helpers ----------------------------------------------------------------

func (m *Manager) positionDir(name string) string {
	return filepath.Join(m.baseDir, name)
}

func (m *Manager) requirementsPath(name string) string {
	return filepath.Join(m.baseDir, name, requirementsFile)
}

func (m *Manager) writeRequirements(name, content string) error {
	path := m.requirementsPath(name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("writing requirements for %q: %w", name, err)
	}
	return nil
}

// validateName ensures position names are filesystem-safe.
func validateName(name string) error {
	if name == "" {
		return fmt.Errorf("position name must not be empty")
	}
	for _, r := range name {
		if !isNameRune(r) {
			return fmt.Errorf("position name %q contains invalid character %q; only letters, digits, hyphens and underscores are allowed", name, r)
		}
	}
	return nil
}

func isNameRune(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '-' || r == '_'
}

// NotFoundError is returned when a requested position does not exist.
type NotFoundError struct {
	Name string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("position %q not found", e.Name)
}
