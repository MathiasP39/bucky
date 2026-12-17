package internal

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/list"
	"github.com/charmbracelet/x/ansi"
)

func renderBucketPage(t *testing.T, params Parameters) string {
	t.Helper()
	p := newBucketListPage(nil, Endpoint{Buckets: []string{"photos", "backups"}}, params)
	p.SetSize(60, 20)
	p.Update(p.loadBuckets())
	return ansi.Strip(p.View())
}

func TestStyledBuckets(t *testing.T) {
	styled := renderBucketPage(t, Parameters{StyledBuckets: true})
	t.Log("\n" + styled)
	if !strings.Contains(styled, strings.TrimSpace(bucketArt[1])) || !strings.Contains(styled, "photos") {
		t.Fatalf("seaux attendus :\n%s", styled)
	}
	plain := renderBucketPage(t, Parameters{StyledBuckets: false})
	if strings.Contains(plain, strings.TrimSpace(bucketArt[1])) || !strings.Contains(plain, "photos") {
		t.Fatalf("affichage par défaut attendu :\n%s", plain)
	}
}

// Le nom d'un bucket trop long est tronqué pour tenir sur la ligne.
func TestBucketDelegateTruncates(t *testing.T) {
	l := list.New([]list.Item{bucketItem{name: strings.Repeat("x", 100)}}, bucketDelegate{}, 30, 10)
	var b strings.Builder
	bucketDelegate{}.Render(&b, l, 0, l.Items()[0])
	for _, line := range strings.Split(b.String(), "\n") {
		if w := ansi.StringWidth(line); w > 30 {
			t.Fatalf("ligne de largeur %d > 30 : %q", w, ansi.Strip(line))
		}
	}
}
