package internal

import (
	"context"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/lifecycle"
)

// openLifecycleMsg demande l'ouverture de l'éditeur de lifecycle d'un bucket.
type openLifecycleMsg struct{ bucket string }

type lifecycleSavedMsg struct {
	status string
	err    error
}

var selectedBarStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("5"))

// lifecyclePage liste et édite les règles de lifecycle d'un bucket ; la
// policy d'accès est rappelée en bas, en lecture seule.
type lifecyclePage struct {
	client *minio.Client
	bucket string

	rules   []lifecycle.Rule
	details *bucketDetailsMsg // nil tant que le chargement n'est pas fini
	cursor  int
	offset  int // première règle affichée

	form    *ruleForm
	confirm *confirmModal
	pending bool   // écriture en cours : les touches sont ignorées
	status  string // dernier message affiché sous la liste

	width, height int
}

func newLifecyclePage(client *minio.Client, bucket string) *lifecyclePage {
	return &lifecyclePage{client: client, bucket: bucket}
}

func (p *lifecyclePage) Init() tea.Cmd {
	return loadBucketDetails(p.client, p.bucket)
}

func (p *lifecyclePage) SetSize(width, height int) {
	p.width, p.height = width, height
}

func (p *lifecyclePage) Update(msg tea.Msg) (page, tea.Cmd) {
	switch msg := msg.(type) {
	case bucketDetailsMsg:
		p.details = &msg
		p.rules = nil
		if msg.lifecycle != nil {
			p.rules = msg.lifecycle.Rules
		}
		p.cursor = min(p.cursor, max(len(p.rules)-1, 0))
		return p, nil

	case lifecycleSavedMsg:
		p.pending = false
		p.status = msg.status
		if msg.err != nil {
			p.status = errorStyle.Render("Erreur : " + msg.err.Error())
		}
		// On relit la configuration réelle du serveur dans tous les cas.
		return p, loadBucketDetails(p.client, p.bucket)

	case tea.KeyPressMsg:
		return p, p.handleKey(msg)
	}

	if p.form != nil {
		cmd, _, _, _ := p.form.Update(msg) // clignotement du curseur…
		return p, cmd
	}
	return p, nil
}

func (p *lifecyclePage) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	if p.pending {
		return nil
	}
	if p.form != nil {
		cmd, rule, saved, closed := p.form.Update(msg)
		switch {
		case closed:
			p.form = nil
		case saved:
			rules := slices.Clone(p.rules)
			status := "Règle " + rule.ID + " modifiée"
			if p.form.index >= 0 {
				rules[p.form.index] = rule
			} else {
				rules = append(rules, rule)
				p.cursor = len(rules) - 1
				status = "Règle " + rule.ID + " ajoutée"
			}
			p.form = nil
			return p.save(rules, status)
		}
		return cmd
	}
	if p.confirm != nil {
		cmd, closed := p.confirm.Update(msg)
		if closed {
			p.confirm = nil
		}
		if cmd != nil {
			p.pending = true
		}
		return cmd
	}

	if p.details == nil {
		if msg.String() == "esc" {
			return func() tea.Msg { return backMsg{} }
		}
		return nil
	}
	hasRule := len(p.rules) > 0
	switch msg.String() {
	case "q":
		return tea.Quit
	case "esc", "backspace":
		return func() tea.Msg { return backMsg{} }
	case "up", "k":
		p.cursor = max(p.cursor-1, 0)
	case "down", "j":
		p.cursor = min(p.cursor+1, max(len(p.rules)-1, 0))
	case "a":
		var cmd tea.Cmd
		p.form, cmd = newRuleForm(p.rules, -1)
		return cmd
	case "e", "enter":
		if hasRule {
			var cmd tea.Cmd
			p.form, cmd = newRuleForm(p.rules, p.cursor)
			return cmd
		}
	case "space", " ":
		if hasRule {
			rules := slices.Clone(p.rules)
			r := &rules[p.cursor]
			if r.Status == "Enabled" {
				r.Status = "Disabled"
				return p.save(rules, "Règle "+r.ID+" désactivée")
			}
			r.Status = "Enabled"
			return p.save(rules, "Règle "+r.ID+" activée")
		}
	case "d":
		if hasRule {
			id := p.rules[p.cursor].ID
			rules := slices.Delete(slices.Clone(p.rules), p.cursor, p.cursor+1)
			p.confirm = &confirmModal{
				question:  "Supprimer la règle " + id + " ?",
				onConfirm: p.saveCmd(rules, "Règle "+id+" supprimée"),
			}
		}
	}
	return nil
}

// save écrit la nouvelle liste de règles sur le serveur.
func (p *lifecyclePage) save(rules []lifecycle.Rule, status string) tea.Cmd {
	p.pending = true
	p.status = hintStyle.Render("Enregistrement…")
	return p.saveCmd(rules, status)
}

func (p *lifecyclePage) saveCmd(rules []lifecycle.Rule, status string) tea.Cmd {
	return func() tea.Msg {
		cfg := lifecycle.NewConfiguration()
		cfg.Rules = rules
		// Une configuration vide supprime le lifecycle du bucket.
		err := p.client.SetBucketLifecycle(context.Background(), p.bucket, cfg)
		return lifecycleSavedMsg{status: status, err: err}
	}
}

func (p *lifecyclePage) View() string {
	base := p.render()
	switch {
	case p.form != nil:
		return overlay(base, p.form.View())
	case p.confirm != nil:
		return overlay(base, p.confirm.View())
	}
	return base
}

func (p *lifecyclePage) render() string {
	header := titleStyle.Render("Lifecycle · "+p.bucket) + "\n\n"
	footer := p.footer()

	var body string
	switch {
	case p.details == nil:
		body = hintStyle.Render("Chargement…")
	case p.details.lcErr != nil:
		body = errorStyle.Render("Erreur : " + p.details.lcErr.Error())
	case len(p.rules) == 0:
		body = hintStyle.Render("Aucune règle : les objets sont conservés indéfiniment.\nAppuie sur a pour en créer une.")
	default:
		body = p.renderRules(p.height - lipgloss.Height(header) - lipgloss.Height(footer) - 1)
	}
	return header + body + "\n" + footer
}

// renderRules affiche les règles qui tiennent dans la hauteur donnée, en
// gardant la règle sélectionnée visible.
func (p *lifecyclePage) renderRules(height int) string {
	blocks := make([]string, len(p.rules))
	for i, r := range p.rules {
		block := strings.TrimSuffix(renderRule(r), "\n")
		bar := "  "
		if i == p.cursor {
			bar = selectedBarStyle.Render("▌ ")
		}
		lines := strings.Split(block, "\n")
		for j := range lines {
			lines[j] = bar + lines[j]
		}
		blocks[i] = strings.Join(lines, "\n") + "\n"
	}

	// Ajuste le décalage pour que la règle sélectionnée soit visible.
	p.offset = min(p.offset, p.cursor)
	for p.offset < p.cursor && blocksHeight(blocks[p.offset:p.cursor+1]) > height {
		p.offset++
	}
	var b strings.Builder
	used := 0
	if p.offset > 0 {
		b.WriteString(hintStyle.Render("  ↑ autres règles") + "\n")
		used++
	}
	for i := p.offset; i < len(blocks); i++ {
		h := lipgloss.Height(blocks[i]) + 1
		if used+h > height && i > p.cursor {
			b.WriteString(hintStyle.Render("  ↓ autres règles") + "\n")
			break
		}
		b.WriteString(blocks[i] + "\n")
		used += h
	}
	return b.String()
}

func blocksHeight(blocks []string) int {
	h := 0
	for _, b := range blocks {
		h += lipgloss.Height(b) + 1
	}
	return h
}

func (p *lifecyclePage) footer() string {
	var b strings.Builder
	b.WriteString(secondaryStyle.Bold(true).Render("▍Policy d'accès") + "\n")
	switch {
	case p.details == nil:
	case p.details.policyErr != nil:
		b.WriteString(errorStyle.Render("Erreur : "+p.details.policyErr.Error()) + "\n")
	case p.details.policy == "":
		b.WriteString(secondaryStyle.Render("Privé : aucune policy.") + "\n")
	default:
		lines := strings.Split(summarizePolicy(p.details.policy), "\n")
		if len(lines) > 2 {
			lines = append(lines[:2], "…")
		}
		b.WriteString(secondaryStyle.Width(p.width).MaxHeight(3).Render(strings.Join(lines, "\n")) + "\n")
	}
	b.WriteString("\n")
	if p.status != "" {
		b.WriteString(p.status + "\n")
	}
	b.WriteString(hintStyle.Render("a ajouter • enter/e modifier • espace activer/désactiver • d supprimer • esc retour"))
	return b.String()
}
