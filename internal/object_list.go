package internal

import (
	"context"
	"log/slog"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/dustin/go-humanize"
	"github.com/minio/minio-go/v7"
)

type objectItem struct {
	key  string
	size int64
}

func (o objectItem) Title() string       { return o.key }
func (o objectItem) Description() string { return humanize.IBytes(uint64(o.size)) }
func (o objectItem) FilterValue() string { return o.key }

type objectsLoadedMsg struct {
	items []list.Item
	err   error
}

// objectListPage affiche les objets d'un bucket.
type objectListPage struct {
	client *minio.Client
	bucket string
	list   list.Model
	upload *uploadPicker // sélecteur de fichier, nil si fermé
	delete *confirmModal // confirmation de suppression, nil si fermée
	height int

	selectAfterLoad string // objet à sélectionner au prochain chargement
}

var objectKeys = []key.Binding{
	key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "upload")),
	key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "télécharger")),
	key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "supprimer")),
	key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "retour")),
}

func newObjectListPage(client *minio.Client, bucket string) *objectListPage {
	return &objectListPage{client: client, bucket: bucket, list: newList(bucket, objectKeys)}
}

func (p *objectListPage) Init() tea.Cmd {
	return tea.Batch(p.list.StartSpinner(), p.loadObjects)
}

func (p *objectListPage) SetSize(width, height int) {
	p.height = height
	p.list.SetSize(width, height)
	if p.upload != nil {
		p.upload.SetHeight(height)
	}
}

func (p *objectListPage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case objectsLoadedMsg:
		p.list.StopSpinner()
		if msg.err != nil {
			slog.Error("listing objects", "bucket", p.bucket, "error", msg.err)
			return p, p.list.NewStatusMessage("Erreur : " + msg.err.Error())
		}
		cmd := p.list.SetItems(msg.items)
		if p.selectAfterLoad != "" {
			for i, item := range msg.items {
				if item.(objectItem).key == p.selectAfterLoad {
					p.list.Select(i)
				}
			}
			p.selectAfterLoad = ""
		}
		return p, cmd

	case objectUploadedMsg:
		if msg.err != nil {
			p.list.StopSpinner()
			slog.Error("uploading object", "bucket", p.bucket, "key", msg.key, "error", msg.err)
			return p, p.list.NewStatusMessage("Erreur : " + msg.err.Error())
		}
		p.selectAfterLoad = msg.key
		return p, tea.Batch(p.list.NewStatusMessage(msg.key+" uploadé"), p.loadObjects)

	case objectDownloadedMsg:
		p.list.StopSpinner()
		if msg.err != nil {
			slog.Error("downloading object", "bucket", p.bucket, "key", msg.key, "error", msg.err)
			return p, p.list.NewStatusMessage("Erreur : " + msg.err.Error())
		}
		return p, p.list.NewStatusMessage("Téléchargé dans " + msg.dest)

	case objectDeletedMsg:
		if msg.err != nil {
			p.list.StopSpinner()
			slog.Error("deleting object", "bucket", p.bucket, "key", msg.key, "error", msg.err)
			return p, p.list.NewStatusMessage("Erreur : " + msg.err.Error())
		}
		return p, tea.Batch(p.list.NewStatusMessage(msg.key+" supprimé"), p.loadObjects)

	case tea.KeyPressMsg:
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
		if p.upload != nil {
			if msg.String() == "esc" {
				p.upload = nil
				return p, nil
			}
			cmd, path := p.upload.Update(msg)
			if path == "" {
				return p, cmd
			}
			p.upload = nil
			return p, tea.Batch(
				p.list.NewStatusMessage("Upload de "+path+"…"),
				p.list.StartSpinner(),
				uploadFile(p.client, p.bucket, path),
			)
		}
		if p.list.SettingFilter() {
			break
		}
		switch msg.String() {
		case "q":
			return p, tea.Quit
		case "u":
			var cmd tea.Cmd
			p.upload, cmd = newUploadPicker(p.bucket, p.height)
			return p, cmd
		case "t":
			if item, ok := p.list.SelectedItem().(objectItem); ok {
				return p, tea.Batch(
					p.list.NewStatusMessage("Téléchargement de "+item.key+"…"),
					p.list.StartSpinner(),
					downloadObject(p.client, p.bucket, item.key),
				)
			}
		case "d":
			if item, ok := p.list.SelectedItem().(objectItem); ok {
				p.delete = &confirmModal{
					question:  "Supprimer " + item.key + " de " + p.bucket + " ?",
					onConfirm: deleteObject(p.client, p.bucket, item.key),
				}
				return p, nil
			}
		case "esc", "backspace":
			if p.list.FilterState() == list.Unfiltered {
				return p, func() tea.Msg { return backMsg{} }
			}
		}
	}

	var cmds []tea.Cmd
	if p.upload != nil {
		// Messages internes du sélecteur (lecture des dossiers…).
		cmd, _ := p.upload.Update(msg)
		cmds = append(cmds, cmd)
	}
	var cmd tea.Cmd
	p.list, cmd = p.list.Update(msg)
	return p, tea.Batch(append(cmds, cmd)...)
}

func (p *objectListPage) View() string {
	switch {
	case p.upload != nil:
		return p.upload.View()
	case p.delete != nil:
		return overlay(p.list.View(), p.delete.View())
	}
	return p.list.View()
}

func (p *objectListPage) loadObjects() tea.Msg {
	var items []list.Item
	opts := minio.ListObjectsOptions{Recursive: true}
	for obj := range p.client.ListObjects(context.Background(), p.bucket, opts) {
		if obj.Err != nil {
			return objectsLoadedMsg{err: obj.Err}
		}
		items = append(items, objectItem{key: obj.Key, size: obj.Size})
	}
	return objectsLoadedMsg{items: items}
}
