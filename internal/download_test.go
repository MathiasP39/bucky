package internal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFreePath(t *testing.T) {
	dir := t.TempDir()
	got, _ := freePath(dir, "a.txt")
	if want := filepath.Join(dir, "a.txt"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "a (1).txt"), nil, 0o644)
	got, _ = freePath(dir, "a.txt")
	if want := filepath.Join(dir, "a (2).txt"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestXDGDownloadDir(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".config"), 0o755)
	os.WriteFile(filepath.Join(home, ".config", "user-dirs.dirs"),
		[]byte("XDG_DESKTOP_DIR=\"$HOME/Bureau\"\nXDG_DOWNLOAD_DIR=\"$HOME/Téléchargements\"\n"), 0o644)
	if got, want := xdgDownloadDir(home), filepath.Join(home, "Téléchargements"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
