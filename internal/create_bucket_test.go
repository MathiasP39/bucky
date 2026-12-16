package internal

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func press(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case " ":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	return tea.KeyPressMsg{Code: rune(s[0]), Text: s}
}

func TestCreateBucketModalRejectsInvalidName(t *testing.T) {
	m, _ := newCreateBucketModal(nil)
	m.input.SetValue("AB") // trop court et en majuscules
	cmd, closed := m.Update(press("enter"))
	if closed || cmd != nil || m.pending {
		t.Fatalf("un nom invalide ne doit lancer aucune création")
	}
	if m.err == "" {
		t.Fatalf("une erreur de validation est attendue")
	}
}

func TestCreateBucketModalValidName(t *testing.T) {
	m, _ := newCreateBucketModal(nil)
	m.input.SetValue("mon-bucket")
	cmd, closed := m.Update(press("enter"))
	if closed || cmd == nil || !m.pending {
		t.Fatalf("un nom valide doit lancer la création")
	}
}

func TestCreateBucketModalEscCloses(t *testing.T) {
	m, _ := newCreateBucketModal(nil)
	if _, closed := m.Update(press("esc")); !closed {
		t.Fatalf("esc doit fermer la modale")
	}
}
