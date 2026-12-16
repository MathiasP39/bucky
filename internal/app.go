package internal

import (
	"image/color"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/minio/minio-go/v7"
)

// Couleurs du terminal pendant l'exécution, restaurées à la sortie.
var (
	backgroundColor color.Color = lipgloss.Color("#000000")
	foregroundColor color.Color = lipgloss.Color("#dddddd")
)

// Mise en page : le contenu occupe une zone limitée, centrée horizontalement
// et placée dans le bas de l'écran.
const (
	maxContentWidth = 80
	contentHeightPc = 70  // hauteur du contenu, en % du terminal
	contentVPos     = 0.8 // 0 = haut, 0.5 = centre, 1 = bas
	minContentH     = 10
)

// contentSize calcule la taille de la zone de contenu pour un terminal donné.
func contentSize(width, height int) (int, int) {
	w := min(max(width-4, 0), maxContentWidth)
	h := min(max(height*contentHeightPc/100, minContentH), height)
	return w, h
}

// overlay superpose top au centre de base.
func overlay(base, top string) string {
	x := max((lipgloss.Width(base)-lipgloss.Width(top))/2, 0)
	y := max((lipgloss.Height(base)-lipgloss.Height(top))/2, 0)
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(base),
		lipgloss.NewLayer(top).X(x).Y(y).Z(1),
	).Render()
}

// openBucketMsg demande l'ouverture de la page des objets d'un bucket.
type openBucketMsg struct{ name string }

// backMsg demande le retour à la liste des buckets.
type backMsg struct{}

// page est une page de l'application.
type page interface {
	Init() tea.Cmd
	Update(tea.Msg) (page, tea.Cmd)
	View() string
	SetSize(width, height int)
}

// App est le modèle racine : il route les messages vers la page courante
// et gère la navigation entre pages.
type App struct {
	client  *minio.Client
	buckets *bucketListPage
	current page
	width   int
	height  int
}

func NewApp(client *minio.Client) *App {
	buckets := newBucketListPage(client)
	return &App{client: client, buckets: buckets, current: buckets}
}

func (a *App) Init() tea.Cmd {
	return a.current.Init()
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return a, tea.Quit
		}
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.current.SetSize(contentSize(a.width, a.height))
		return a, nil
	case openBucketMsg:
		return a, a.show(newObjectListPage(a.client, msg.name))
	case openLifecycleMsg:
		return a, a.show(newLifecyclePage(a.client, msg.bucket))
	case backMsg:
		return a, a.show(a.buckets)
	}

	var cmd tea.Cmd
	a.current, cmd = a.current.Update(msg)
	return a, cmd
}

func (a *App) show(p page) tea.Cmd {
	a.current = p
	p.SetSize(contentSize(a.width, a.height))
	return p.Init()
}

func (a *App) View() tea.View {
	// Le contenu est d'abord calé à gauche dans une zone de taille fixe, pour
	// que Place centre le bloc entier et non chaque ligne séparément.
	w, h := contentSize(a.width, a.height)
	box := lipgloss.NewStyle().Width(w).MaxHeight(h).Render(a.current.View())
	content := lipgloss.Place(a.width, a.height, lipgloss.Center, contentVPos, box)
	v := tea.NewView(content)
	v.AltScreen = true
	v.BackgroundColor = backgroundColor
	v.ForegroundColor = foregroundColor
	return v
}

var _ tea.Model = (*App)(nil)
