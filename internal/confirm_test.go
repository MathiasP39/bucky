package internal

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestConfirmModal(t *testing.T) {
	action := func() tea.Msg { return nil }
	cases := []struct {
		key     tea.KeyPressMsg
		confirm bool
		closed  bool
	}{
		{press("y"), true, true},
		{press("o"), true, true},
		{press("enter"), true, true},
		{press("n"), false, true},
		{press("esc"), false, true},
		{press("x"), false, false},
	}
	for _, c := range cases {
		m := &confirmModal{question: "?", onConfirm: action}
		cmd, closed := m.Update(c.key)
		if (cmd != nil) != c.confirm || closed != c.closed {
			t.Errorf("touche %q : confirm=%v closed=%v, attendu %v %v",
				c.key.String(), cmd != nil, closed, c.confirm, c.closed)
		}
	}
}
