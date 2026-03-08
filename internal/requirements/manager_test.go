package requirements

import (
	"os"
	"path/filepath"
	"testing"
)

func newTempManager(t *testing.T) (*Manager, string) {
	t.Helper()
	dir := t.TempDir()
	return New(dir), dir
}

func TestCreateAndGet(t *testing.T) {
	m, _ := newTempManager(t)

	if err := m.Create("backend-eng", "# Requirements\n\n- Go experience"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	pos, err := m.Get("backend-eng")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if pos.Name != "backend-eng" {
		t.Errorf("Name = %q, want backend-eng", pos.Name)
	}
}

func TestCreate_Duplicate(t *testing.T) {
	m, _ := newTempManager(t)
	_ = m.Create("dup", "content")
	if err := m.Create("dup", "content2"); err == nil {
		t.Error("expected error on duplicate Create")
	}
}

func TestGet_NotFound(t *testing.T) {
	m, _ := newTempManager(t)
	_, err := m.Get("ghost")
	if err == nil {
		t.Fatal("expected NotFoundError")
	}
	var nfe *NotFoundError
	if !isNotFound(err, &nfe) {
		t.Errorf("expected *NotFoundError, got %T", err)
	}
}

func isNotFound(err error, target **NotFoundError) bool {
	if nfe, ok := err.(*NotFoundError); ok {
		*target = nfe
		return true
	}
	return false
}

func TestList(t *testing.T) {
	m, _ := newTempManager(t)
	_ = m.Create("pos-a", "A")
	_ = m.Create("pos-b", "B")

	list, err := m.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("List() len = %d, want 2", len(list))
	}
}

func TestAppend(t *testing.T) {
	m, _ := newTempManager(t)
	_ = m.Create("pos", "line1")
	if err := m.Append("pos", "line2"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	pos, _ := m.Get("pos")
	if pos.Requirements != "line1\nline2" {
		t.Errorf("Requirements = %q, want %q", pos.Requirements, "line1\nline2")
	}
}

func TestReplace(t *testing.T) {
	m, _ := newTempManager(t)
	_ = m.Create("pos", "old content")
	if err := m.Replace("pos", "new content"); err != nil {
		t.Fatalf("Replace: %v", err)
	}
	pos, _ := m.Get("pos")
	if pos.Requirements != "new content" {
		t.Errorf("Requirements = %q, want %q", pos.Requirements, "new content")
	}
}

func TestDelete(t *testing.T) {
	m, dir := newTempManager(t)
	_ = m.Create("pos", "content")
	if err := m.Delete("pos"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "pos")); !os.IsNotExist(err) {
		t.Error("expected position directory to be removed")
	}
}

func TestValidateName(t *testing.T) {
	valid := []string{"my-pos", "pos_1", "Backend"}
	for _, v := range valid {
		if err := validateName(v); err != nil {
			t.Errorf("validateName(%q) unexpected error: %v", v, err)
		}
	}
	invalid := []string{"", "pos name", "pos/name", "pos.name"}
	for _, v := range invalid {
		if err := validateName(v); err == nil {
			t.Errorf("validateName(%q) expected error", v)
		}
	}
}
