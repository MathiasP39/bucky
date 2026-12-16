package internal

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/minio/minio-go/v7"
)

type objectDownloadedMsg struct {
	key  string
	dest string
	err  error
}

// downloadObject télécharge l'objet dans le dossier de téléchargement de
// l'utilisateur, sans jamais écraser un fichier existant.
func downloadObject(client *minio.Client, bucket, key string) tea.Cmd {
	return func() tea.Msg {
		dest, err := freePath(downloadDir(), path.Base(key))
		if err == nil {
			err = client.FGetObject(context.Background(), bucket, key, dest, minio.GetObjectOptions{})
		}
		return objectDownloadedMsg{key: key, dest: dest, err: err}
	}
}

// downloadDir renvoie le dossier de téléchargement XDG, ~/Downloads à défaut,
// ou le dossier personnel s'il n'existe pas.
func downloadDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	dir := filepath.Join(home, "Downloads")
	if xdg := xdgDownloadDir(home); xdg != "" {
		dir = xdg
	}
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		return dir
	}
	return home
}

// xdgDownloadDir lit XDG_DOWNLOAD_DIR dans ~/.config/user-dirs.dirs.
func xdgDownloadDir(home string) string {
	f, err := os.Open(filepath.Join(home, ".config", "user-dirs.dirs"))
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		value, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "XDG_DOWNLOAD_DIR=")
		if ok {
			value = strings.Trim(value, `"`)
			return strings.Replace(value, "$HOME", home, 1)
		}
	}
	return ""
}

// freePath renvoie dir/name, ou dir/name (1), (2)… si le fichier existe déjà.
func freePath(dir, name string) (string, error) {
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for i := 0; i < 1000; i++ {
		candidate := name
		if i > 0 {
			candidate = fmt.Sprintf("%s (%d)%s", stem, i, ext)
		}
		p := filepath.Join(dir, candidate)
		if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
			return p, nil
		}
	}
	return "", fmt.Errorf("aucun nom libre pour %s dans %s", name, dir)
}
