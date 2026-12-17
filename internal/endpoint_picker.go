package internal

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// openEndpointPickerMsg demande l'ouverture du choix d'endpoint.
type openEndpointPickerMsg struct{}

// nextEndpointMsg demande le passage immédiat à l'endpoint suivant.
type nextEndpointMsg struct{}

var (
	pickerCursorStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))
	pickerHostStyle   = hintStyle
)

// endpointPicker est la modale de choix de l'endpoint.
type endpointPicker struct {
	names   []string
	hosts   []string
	current int // endpoint actif, signalé dans la liste
	cursor  int
}

func newEndpointPicker(tabs []endpointTab, current int) *endpointPicker {
	p := &endpointPicker{current: current, cursor: current}
	for _, t := range tabs {
		p.names = append(p.names, t.name)
		p.hosts = append(p.hosts, t.host)
	}
	return p
}

// Update renvoie l'index choisi (-1 si aucun) et closed=true quand la
// modale doit être fermée.
func (p *endpointPicker) Update(msg tea.KeyPressMsg) (chosen int, closed bool) {
	n := len(p.names)
	switch s := msg.String(); s {
	case "up", "k", "shift+tab":
		p.cursor = (p.cursor - 1 + n) % n
	case "down", "j", "tab":
		p.cursor = (p.cursor + 1) % n
	case "enter":
		return p.cursor, true
	case "esc", "q":
		return -1, true
	default:
		// Accès direct par numéro (1 à 9).
		if i, err := strconv.Atoi(s); err == nil && i >= 1 && i <= n {
			return i - 1, true
		}
	}
	return -1, false
}

func (p *endpointPicker) View() string {
	width := 0
	for _, name := range p.names {
		width = max(width, lipgloss.Width(name))
	}

	var b strings.Builder
	b.WriteString("Choisir un endpoint\n\n")
	for i, name := range p.names {
		num := "  "
		if i < 9 {
			num = strconv.Itoa(i+1) + " "
		}
		line := num + name + strings.Repeat(" ", width-lipgloss.Width(name)) +
			"  " + pickerHostStyle.Render(p.hosts[i])
		if i == p.current {
			line += hintStyle.Render("  (actuel)")
		}
		if i == p.cursor {
			b.WriteString(pickerCursorStyle.Render("> ") + line)
		} else {
			b.WriteString("  " + line)
		}
		b.WriteString("\n")
	}
	b.WriteString("\n" + hintStyle.Render("↑/↓ : choisir • enter/1-9 : valider • esc : annuler"))
	return popupStyle.Render(b.String())
}
