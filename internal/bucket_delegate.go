package internal

import (
	"fmt"
	"hash/fnv"
	"io"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// bucketDelegate dessine chaque bucket sous la forme d'un petit seau coloré,
// à la place de l'affichage par défaut de la liste (paramètre styled-buckets).
//
//	 ╭───╮
//	▕▀▀▀▀▀▏ photos
//	 ╲▄▄▄╱  Bucket
type bucketDelegate struct{}

// bucketArt : anse, bord, fond. Toutes les lignes ont la même largeur.
var bucketArt = [3]string{
	"  ╭───╮  ",
	" ▕▀▀▀▀▀▏ ",
	"  ╲▄▄▄╱  ",
}

// bucketColors : chaque bucket garde la même couleur d'un lancement à l'autre.
var bucketColors = []string{"#ff8700", "#5fafff", "#87d75f", "#ff5f87", "#d7af5f", "#af87ff", "#5fd7d7"}

var (
	bucketHandleStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	bucketNameStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#dddddd"))
	bucketSelNameStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#EE6FF8")).Bold(true)
	bucketDescStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#777777"))
	bucketSelDescStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#AD58B4"))
	bucketDimmedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#4D4D4D"))
	bucketCursorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#AD58B4"))
	bucketMatchStyle    = lipgloss.NewStyle().Underline(true)
	bucketArtWidth      = lipgloss.Width(bucketArt[0])
	bucketCursorWidth   = 2
	bucketTextMinWidth  = 4
	bucketDelegateLines = len(bucketArt)
)

func (bucketDelegate) Height() int                         { return bucketDelegateLines }
func (bucketDelegate) Spacing() int                        { return 1 }
func (bucketDelegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

// bucketColor choisit une couleur stable à partir du nom.
func bucketColor(name string) lipgloss.Style {
	h := fnv.New32a()
	h.Write([]byte(name))
	return lipgloss.NewStyle().Foreground(lipgloss.Color(bucketColors[h.Sum32()%uint32(len(bucketColors))]))
}

func (bucketDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	b, ok := item.(bucketItem)
	if !ok || m.Width() <= 0 {
		return
	}

	var (
		selected    = index == m.Index()
		emptyFilter = m.FilterState() == list.Filtering && m.FilterValue() == ""
		isFiltered  = m.FilterState() == list.Filtering || m.FilterState() == list.FilterApplied
	)

	textWidth := max(m.Width()-bucketCursorWidth-bucketArtWidth, bucketTextMinWidth)
	name := ansi.Truncate(b.Title(), textWidth, "…")
	desc := ansi.Truncate(b.Description(), textWidth, "…")

	handle, body := bucketHandleStyle, bucketColor(b.name)
	nameStyle, descStyle, cursor := bucketNameStyle, bucketDescStyle, "  "
	switch {
	case emptyFilter:
		handle, body, nameStyle, descStyle = bucketDimmedStyle, bucketDimmedStyle, bucketDimmedStyle, bucketDimmedStyle
	case selected && m.FilterState() != list.Filtering:
		nameStyle, descStyle = bucketSelNameStyle, bucketSelDescStyle
		cursor = bucketCursorStyle.Render("▌ ")
	}

	if isFiltered && !emptyFilter {
		unmatched := nameStyle.Inline(true)
		name = lipgloss.StyleRunes(name, m.MatchesForItem(index), unmatched.Inherit(bucketMatchStyle), unmatched)
	} else {
		name = nameStyle.Render(name)
	}

	lines := []string{
		cursor + handle.Render(bucketArt[0]),
		cursor + body.Render(bucketArt[1]) + name,
		cursor + body.Render(bucketArt[2]) + descStyle.Render(desc),
	}
	fmt.Fprint(w, strings.Join(lines, "\n"))
}

var _ list.ItemDelegate = bucketDelegate{}
