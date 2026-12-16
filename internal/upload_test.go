package internal

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestUploadPickerSelectsFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(file, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}

	u, cmd := newUploadPicker("test", 30)
	u.picker.CurrentDirectory = dir
	cmd = u.picker.Init()
	u.Update(cmd()) // lecture du dossier

	_, path := u.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if path != file {
		t.Fatalf("chemin sélectionné = %q, attendu %q", path, file)
	}
}
