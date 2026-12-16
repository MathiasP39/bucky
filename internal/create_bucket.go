package internal

import (
	"context"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/s3utils"
)

type bucketCreatedMsg struct {
	bucket string
	err    error
}

var (
	errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	hintStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

// createBucketModal est la modale de saisie du nom d'un nouveau bucket.
type createBucketModal struct {
	client  *minio.Client
	input   textinput.Model
	err     string
	pending bool
}

func newCreateBucketModal(client *minio.Client) (*createBucketModal, tea.Cmd) {
	input := textinput.New()
	input.Placeholder = "nom-du-bucket"
	input.CharLimit = 63
	input.SetWidth(40)
	cmd := input.Focus()
	return &createBucketModal{client: client, input: input}, cmd
}

// Update renvoie closed=true quand la modale doit être fermée sans création.
func (m *createBucketModal) Update(msg tea.Msg) (cmd tea.Cmd, closed bool) {
	switch msg := msg.(type) {
	case bucketCreatedMsg:
		m.pending = false
		if msg.err != nil {
			m.err = msg.err.Error()
		}
		return nil, false

	case tea.KeyPressMsg:
		if m.pending {
			return nil, false
		}
		switch msg.String() {
		case "esc":
			return nil, true
		case "enter":
			name := m.input.Value()
			if err := s3utils.CheckValidBucketNameStrict(name); err != nil {
				m.err = err.Error()
				return nil, false
			}
			m.err = ""
			m.pending = true
			return m.create(name), false
		}
	}

	m.input, cmd = m.input.Update(msg)
	return cmd, false
}

func (m *createBucketModal) View() string {
	content := "Nouveau bucket\n\n" + m.input.View() + "\n\n"
	switch {
	case m.pending:
		content += hintStyle.Render("Création…")
	case m.err != "":
		content += errorStyle.Render(m.err)
	default:
		content += hintStyle.Render("enter : créer • esc : annuler")
	}
	return popupStyle.Render(content)
}

func (m *createBucketModal) create(name string) tea.Cmd {
	return func() tea.Msg {
		err := m.client.MakeBucket(context.Background(), name, minio.MakeBucketOptions{})
		return bucketCreatedMsg{bucket: name, err: err}
	}
}
