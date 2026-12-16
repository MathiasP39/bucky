package internal

import (
	"context"
	"os"
	"path/filepath"

	"charm.land/bubbles/v2/filepicker"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/minio/minio-go/v7"
)

type objectUploadedMsg struct {
	key string
	err error
}

var titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))

// uploadPicker est la vue de sélection du fichier local à uploader.
type uploadPicker struct {
	bucket string
	picker filepicker.Model
}

// pickerChrome est le nombre de lignes occupées autour du sélecteur
// (titre, dossier courant, aide et espacements).
const pickerChrome = 6

func newUploadPicker(bucket string, height int) (*uploadPicker, tea.Cmd) {
	fp := filepicker.New()
	if home, err := os.UserHomeDir(); err == nil {
		fp.CurrentDirectory = home
	}
	fp.AutoHeight = false
	fp.SetHeight(max(height-pickerChrome, 3))
	// esc sert à annuler l'upload : on le retire de la touche « dossier parent ».
	fp.KeyMap.Back = key.NewBinding(key.WithKeys("h", "backspace", "left"))
	return &uploadPicker{bucket: bucket, picker: fp}, fp.Init()
}

func (u *uploadPicker) SetHeight(height int) {
	u.picker.SetHeight(max(height-pickerChrome, 3))
}

// Update renvoie le chemin du fichier choisi, ou une chaîne vide.
func (u *uploadPicker) Update(msg tea.Msg) (tea.Cmd, string) {
	var cmd tea.Cmd
	u.picker, cmd = u.picker.Update(msg)
	if ok, path := u.picker.DidSelectFile(msg); ok {
		return cmd, path
	}
	return cmd, ""
}

func (u *uploadPicker) View() string {
	return titleStyle.Render("Uploader dans "+u.bucket) + "\n" +
		hintStyle.Render(u.picker.CurrentDirectory) + "\n\n" +
		u.picker.View() + "\n\n" +
		hintStyle.Render("↑/↓ : naviguer • → : ouvrir • ← : dossier parent • enter : uploader • esc : annuler")
}

// uploadFile envoie le fichier local à la racine du bucket, sous son nom.
func uploadFile(client *minio.Client, bucket, path string) tea.Cmd {
	return func() tea.Msg {
		name := filepath.Base(path)
		_, err := client.FPutObject(context.Background(), bucket, name, path, minio.PutObjectOptions{})
		return objectUploadedMsg{key: name, err: err}
	}
}
