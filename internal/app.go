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

// Barre des endpoints, affichée au-dessus de la page courante.
var (
	tabStyle       = lipgloss.NewStyle().Padding(0, 1).Foreground(lipgloss.Color("8"))
	activeTabStyle = lipgloss.NewStyle().Padding(0, 1).Bold(true).
			Foreground(lipgloss.Color("#000000")).Background(lipgloss.Color("5"))
)

const tabBarHeight = 2 // ligne des onglets + ligne vide

// endpointTab regroupe ce qui est propre à un endpoint.
type endpointTab struct {
	name    string
	host    string
	client  *minio.Client
	buckets *bucketListPage
}

// App est le modèle racine : il route les messages vers la page courante
// et gère la navigation entre pages et entre endpoints.
type App struct {
	tabs    []endpointTab
	active  int
	picker  *endpointPicker // choix d'endpoint, nil si fermé
	current page
	width   int
	height  int
}

// NewApp crée un client par endpoint ; la connexion n'est établie qu'à
// la première requête.
func NewApp(cfg Config) (*App, error) {
	a := &App{active: cfg.Default}
	for _, ep := range cfg.Endpoints {
		client, err := NewClient(ep)
		if err != nil {
			return nil, err
		}
		a.tabs = append(a.tabs, endpointTab{
			name:    ep.Name,
			host:    ep.Endpoint,
			client:  client,
			buckets: newBucketListPage(client, ep, cfg.Params),
		})
	}
	a.current = a.tab().buckets
	return a, nil
}

func (a *App) tab() endpointTab { return a.tabs[a.active] }

// pageSize renvoie la taille disponible pour une page, sous la barre d'onglets.
func (a *App) pageSize() (int, int) {
	w, h := contentSize(a.width, a.height)
	return w, max(h-tabBarHeight, 0)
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
		if a.picker != nil {
			chosen, closed := a.picker.Update(msg)
			if closed {
				a.picker = nil
			}
			if chosen >= 0 && chosen != a.active {
				a.active = chosen
				return a, a.show(a.tab().buckets)
			}
			return a, nil
		}
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.current.SetSize(a.pageSize())
		return a, nil
	case openBucketMsg:
		return a, a.show(newObjectListPage(a.tab().client, msg.name))
	case openLifecycleMsg:
		return a, a.show(newLifecyclePage(a.tab().client, msg.bucket))
	case backMsg:
		return a, a.show(a.tab().buckets)
	case openEndpointPickerMsg:
		a.picker = newEndpointPicker(a.tabs, a.active)
		return a, nil
	case nextEndpointMsg:
		if len(a.tabs) == 1 {
			return a, a.tab().buckets.list.NewStatusMessage("Un seul endpoint configuré")
		}
		a.active = (a.active + 1) % len(a.tabs)
		return a, a.show(a.tab().buckets)
	}

	var cmd tea.Cmd
	a.current, cmd = a.current.Update(msg)
	return a, cmd
}

func (a *App) show(p page) tea.Cmd {
	a.current = p
	p.SetSize(a.pageSize())
	return p.Init()
}

func (a *App) View() tea.View {
	// Le contenu est d'abord calé à gauche dans une zone de taille fixe, pour
	// que Place centre le bloc entier et non chaque ligne séparément.
	w, h := contentSize(a.width, a.height)
	body := a.tabBar() + "\n\n" + a.current.View()
	boxStyle := lipgloss.NewStyle().Width(w).MaxHeight(h)
	box := boxStyle.Render(body)
	if a.picker != nil {
		// La superposition rogne les lignes : on recale le bloc à la largeur fixe.
		box = boxStyle.Render(overlay(box, a.picker.View()))
	}
	content := lipgloss.Place(a.width, a.height, lipgloss.Center, contentVPos, box)
	v := tea.NewView(content)
	v.AltScreen = true
	v.BackgroundColor = backgroundColor
	v.ForegroundColor = foregroundColor
	return v
}

// tabBar affiche les endpoints, l'actif en surbrillance.
func (a *App) tabBar() string {
	parts := make([]string, len(a.tabs))
	for i, t := range a.tabs {
		if i == a.active {
			parts[i] = activeTabStyle.Render(t.name)
		} else {
			parts[i] = tabStyle.Render(t.name)
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

var _ tea.Model = (*App)(nil)
