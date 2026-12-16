package internal

import (
	"context"
	"log/slog"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/minio/minio-go/v7"
)

type bucketItem struct{ name string }

func (b bucketItem) Title() string       { return b.name }
func (b bucketItem) Description() string { return "Bucket" }
func (b bucketItem) FilterValue() string { return b.name }

type bucketsLoadedMsg struct {
	items []list.Item
	err   error
}

var popupStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("5")).
	Padding(1, 2).
	Margin(1, 2)

// bucketListPage affiche la liste des buckets.
type bucketListPage struct {
	client *minio.Client
	list   list.Model
	create *createBucketModal // modale de création, nil si fermée
	delete *confirmModal      // confirmation de suppression, nil si fermée

	selectAfterLoad string // bucket à sélectionner au prochain chargement
}

var bucketKeys = []key.Binding{
	key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "ouvrir")),
	key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "créer")),
	key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "supprimer")),
	key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "lifecycle")),
}

func newBucketListPage(client *minio.Client) *bucketListPage {
	return &bucketListPage{client: client, list: newList("Buckets", bucketKeys)}
}

func (p *bucketListPage) Init() tea.Cmd {
	return tea.Batch(p.list.StartSpinner(), p.loadBuckets)
}

func (p *bucketListPage) SetSize(width, height int) {
	p.list.SetSize(width, height)
}

func (p *bucketListPage) selected() (string, bool) {
	item, ok := p.list.SelectedItem().(bucketItem)
	return item.name, ok
}

func (p *bucketListPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case bucketsLoadedMsg:
		p.list.StopSpinner()
		if msg.err != nil {
			slog.Error("listing buckets", "error", msg.err)
			return p, p.list.NewStatusMessage("Erreur : " + msg.err.Error())
		}
		cmd := p.list.SetItems(msg.items)
		if p.selectAfterLoad != "" {
			for i, item := range msg.items {
				if item.(bucketItem).name == p.selectAfterLoad {
					p.list.Select(i)
				}
			}
			p.selectAfterLoad = ""
		}
		return p, cmd

	case bucketCreatedMsg:
		if msg.err != nil {
			slog.Error("creating bucket", "bucket", msg.bucket, "error", msg.err)
			if p.create != nil {
				cmd, _ := p.create.Update(msg)
				return p, cmd
			}
			return p, p.list.NewStatusMessage("Erreur : " + msg.err.Error())
		}
		p.create = nil
		p.selectAfterLoad = msg.bucket
		return p, tea.Batch(
			p.list.NewStatusMessage("Bucket "+msg.bucket+" créé"),
			p.list.StartSpinner(),
			p.loadBuckets,
		)

	case bucketDeletedMsg:
		if msg.err != nil {
			p.list.StopSpinner()
			slog.Error("deleting bucket", "bucket", msg.bucket, "error", msg.err)
			return p, p.list.NewStatusMessage("Erreur : " + msg.err.Error())
		}
		return p, tea.Batch(
			p.list.NewStatusMessage("Bucket "+msg.bucket+" supprimé"),
			p.loadBuckets,
		)

	case tea.KeyPressMsg:
		if p.create != nil {
			cmd, closed := p.create.Update(msg)
			if closed {
				p.create = nil
			}
			return p, cmd
		}
		if p.delete != nil {
			cmd, closed := p.delete.Update(msg)
			if closed {
				p.delete = nil
			}
			if cmd != nil {
				return p, tea.Batch(p.list.StartSpinner(), cmd)
			}
			return p, nil
		}
		if p.list.SettingFilter() {
			break
		}
		name, ok := p.selected()
		switch msg.String() {
		case "q":
			return p, tea.Quit
		case "enter":
			if ok {
				return p, func() tea.Msg { return openBucketMsg{name: name} }
			}
		case "a":
			var cmd tea.Cmd
			p.create, cmd = newCreateBucketModal(p.client)
			return p, cmd
		case "d":
			if ok {
				p.delete = &confirmModal{
					question:  "Supprimer le bucket " + name + " ?",
					onConfirm: deleteBucket(p.client, name),
				}
				return p, nil
			}
		case "p":
			if ok {
				return p, func() tea.Msg { return openLifecycleMsg{bucket: name} }
			}
		}
	}

	var cmds []tea.Cmd
	if p.create != nil {
		// Messages internes de la saisie (clignotement du curseur…).
		cmd, _ := p.create.Update(msg)
		cmds = append(cmds, cmd)
	}
	var cmd tea.Cmd
	p.list, cmd = p.list.Update(msg)
	return p, tea.Batch(append(cmds, cmd)...)
}

func (p *bucketListPage) View() string {
	var top string
	switch {
	case p.create != nil:
		top = p.create.View()
	case p.delete != nil:
		top = p.delete.View()
	default:
		return p.list.View()
	}
	return overlay(p.list.View(), top)
}

func (p *bucketListPage) loadBuckets() tea.Msg {
	buckets, err := p.client.ListBuckets(context.Background())
	if err != nil {
		return bucketsLoadedMsg{err: err}
	}
	items := make([]list.Item, 0, len(buckets))
	for _, b := range buckets {
		items = append(items, bucketItem{name: b.Name})
	}
	return bucketsLoadedMsg{items: items}
}
