package internal

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func testApp(t *testing.T) *App {
	t.Helper()
	a, err := NewApp(Config{Endpoints: []Endpoint{
		{Name: "a", Endpoint: "localhost:1", AccessKey: "k", SecretKey: "s", Buckets: []string{"b1"}},
		{Name: "b", Endpoint: "localhost:2", AccessKey: "k", SecretKey: "s", Buckets: []string{"b2"}},
		{Name: "c", Endpoint: "localhost:3", AccessKey: "k", SecretKey: "s", Buckets: []string{"b3"}},
	}, Default: 1})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// pressApp envoie une touche et exécute la commande renvoyée par la page.
func pressApp(a *App, k tea.KeyPressMsg) {
	_, cmd := a.Update(k)
	if cmd != nil {
		a.Update(cmd())
	}
}

func TestEndpointPicker(t *testing.T) {
	a := testApp(t)
	if a.active != 1 || a.current != a.tabs[1].buckets {
		t.Fatalf("démarrage sur l'endpoint par défaut attendu, active=%d", a.active)
	}
	key := func(s string) tea.KeyPressMsg {
		switch s {
		case "tab":
			return tea.KeyPressMsg{Code: tea.KeyTab}
		case "shift+tab":
			return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
		case "down":
			return tea.KeyPressMsg{Code: tea.KeyDown}
		case "enter":
			return tea.KeyPressMsg{Code: tea.KeyEnter}
		case "esc":
			return tea.KeyPressMsg{Code: tea.KeyEscape}
		}
		return tea.KeyPressMsg{Code: rune(s[0]), Text: s}
	}
	for _, step := range []struct {
		keys []string
		want int
	}{
		{[]string{"tab", "down", "enter"}, 2},         // curseur sur l'actuel, puis suivant
		{[]string{"tab", "down", "esc"}, 2},           // annulation
		{[]string{"tab", "1"}, 0},                     // accès direct
		{[]string{"tab", "shift+tab", "enter"}, 2},    // dans la modale : remonte (boucle)
		{[]string{"tab", "down", "down", "enter"}, 1}, // boucle (2 → 0 → 1)
	} {
		for _, k := range step.keys {
			pressApp(a, key(k))
		}
		if a.picker != nil {
			t.Fatalf("%v : la modale doit être fermée", step.keys)
		}
		if a.active != step.want || a.current != a.tabs[step.want].buckets {
			t.Fatalf("%v : active = %d, attendu %d", step.keys, a.active, step.want)
		}
	}

	pressApp(a, key("tab"))
	if a.picker == nil {
		t.Fatal("tab doit ouvrir la modale")
	}
}

func TestStaleBucketsIgnored(t *testing.T) {
	a := testApp(t)
	stale := a.tabs[0].buckets.loadBuckets() // réponse destinée à un autre endpoint
	a.Update(stale)
	if n := len(a.tabs[1].buckets.list.Items()); n != 0 {
		t.Fatalf("la page courante ne doit pas recevoir les buckets d'un autre endpoint (%d items)", n)
	}
	a.Update(a.tabs[1].buckets.loadBuckets())
	if items := a.tabs[1].buckets.list.Items(); len(items) != 1 || items[0].(bucketItem).name != "b2" {
		t.Fatalf("items = %v", items)
	}
}

func TestNextEndpoint(t *testing.T) {
	a := testApp(t)
	shiftTab := tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	for _, want := range []int{2, 0, 1} {
		pressApp(a, shiftTab)
		if a.picker != nil {
			t.Fatal("shift+tab ne doit pas ouvrir la modale")
		}
		if a.active != want || a.current != a.tabs[want].buckets {
			t.Fatalf("active = %d, attendu %d", a.active, want)
		}
	}
}
