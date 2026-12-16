package internal

import (
	"context"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/minio/minio-go/v7"
)

type bucketDeletedMsg struct {
	bucket string
	err    error
}

type objectDeletedMsg struct {
	key string
	err error
}

// newList crée une liste sans les raccourcis de pagination « u » et « d »,
// réservés à l'upload et à la suppression.
func newList(title string, keys []key.Binding) list.Model {
	l := list.New(nil, list.NewDefaultDelegate(), 0, 0)
	l.Title = title
	l.KeyMap.PrevPage.SetKeys("left", "h", "pgup", "b")
	l.KeyMap.NextPage.SetKeys("right", "l", "pgdown", "f")
	l.AdditionalShortHelpKeys = func() []key.Binding { return keys }
	return l
}

// confirmModal demande confirmation avant une action irréversible.
type confirmModal struct {
	question  string
	onConfirm tea.Cmd
}

// Update renvoie closed=true quand la modale doit être fermée, et la
// commande à exécuter si l'utilisateur a confirmé.
func (c *confirmModal) Update(msg tea.KeyPressMsg) (cmd tea.Cmd, closed bool) {
	switch msg.String() {
	case "y", "o", "enter":
		return c.onConfirm, true
	case "n", "esc", "q":
		return nil, true
	}
	return nil, false
}

func (c *confirmModal) View() string {
	return popupStyle.Render(c.question + "\n\n" +
		hintStyle.Render("y/o/enter : confirmer • n/esc : annuler"))
}

func deleteBucket(client *minio.Client, bucket string) tea.Cmd {
	return func() tea.Msg {
		err := client.RemoveBucket(context.Background(), bucket)
		return bucketDeletedMsg{bucket: bucket, err: err}
	}
}

func deleteObject(client *minio.Client, bucket, key string) tea.Cmd {
	return func() tea.Msg {
		err := client.RemoveObject(context.Background(), bucket, key, minio.RemoveObjectOptions{})
		return objectDeletedMsg{key: key, err: err}
	}
}
