package internal

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/minio/minio-go/v7/pkg/lifecycle"
)

// Champs du formulaire de règle.
const (
	fieldID = iota
	fieldPrefix
	fieldExpiration
	fieldNoncurrent
	fieldCount
)

var fieldLabels = [fieldCount]string{
	"Nom de la règle",
	"Préfixe ciblé (vide = tous les objets)",
	"Supprimer les objets après (jours)",
	"Supprimer les anciennes versions après (jours)",
}

var labelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("7"))

// ruleForm crée ou modifie une règle de lifecycle. Les réglages que le
// formulaire ne connaît pas (tags, transitions…) sont conservés tels quels.
type ruleForm struct {
	original lifecycle.Rule
	index    int      // index de la règle modifiée, -1 pour une nouvelle
	otherIDs []string // noms déjà pris par les autres règles
	inputs   [fieldCount]textinput.Model
	focus    int
	err      string
}

func newRuleForm(rules []lifecycle.Rule, index int) (*ruleForm, tea.Cmd) {
	f := &ruleForm{index: index, original: lifecycle.Rule{Status: "Enabled"}}
	if index >= 0 {
		f.original = rules[index]
	}
	for i, r := range rules {
		if i != index {
			f.otherIDs = append(f.otherIDs, r.ID)
		}
	}

	r := f.original
	values := [fieldCount]string{
		fieldID:         r.ID,
		fieldPrefix:     rulePrefix(r),
		fieldExpiration: daysValue(r.Expiration.Days),
		fieldNoncurrent: daysValue(r.NoncurrentVersionExpiration.NoncurrentDays),
	}
	for i := range f.inputs {
		in := textinput.New()
		in.Prompt = "› "
		in.SetWidth(40)
		in.SetValue(values[i])
		if i >= fieldExpiration {
			in.CharLimit = 5
			in.Placeholder = "—"
		}
		f.inputs[i] = in
	}
	f.inputs[fieldID].Placeholder = "ex. purge-temp"
	f.inputs[fieldPrefix].Placeholder = "ex. temp/"
	return f, f.inputs[0].Focus()
}

func daysValue(d lifecycle.ExpirationDays) string {
	if d == 0 {
		return ""
	}
	return strconv.Itoa(int(d))
}

// rulePrefix renvoie le préfixe ciblé, quel que soit le format de filtre.
func rulePrefix(r lifecycle.Rule) string {
	for _, p := range []string{r.RuleFilter.Prefix, r.RuleFilter.And.Prefix, r.Prefix} {
		if p != "" {
			return p
		}
	}
	return ""
}

// Update renvoie la règle validée (saved=true) ou closed=true si annulé.
func (f *ruleForm) Update(msg tea.Msg) (cmd tea.Cmd, rule lifecycle.Rule, saved, closed bool) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "esc":
			return nil, rule, false, true
		case "tab", "down":
			return f.setFocus(f.focus + 1), rule, false, false
		case "shift+tab", "up":
			return f.setFocus(f.focus - 1), rule, false, false
		case "enter":
			rule, err := f.rule()
			if err != nil {
				f.err = err.Error()
				return nil, rule, false, false
			}
			return nil, rule, true, false
		}
	}
	f.inputs[f.focus], cmd = f.inputs[f.focus].Update(msg)
	return cmd, rule, false, false
}

func (f *ruleForm) setFocus(i int) tea.Cmd {
	f.inputs[f.focus].Blur()
	f.focus = (i + fieldCount) % fieldCount
	return f.inputs[f.focus].Focus()
}

// rule construit la règle à partir des champs, ou renvoie l'erreur de saisie.
func (f *ruleForm) rule() (lifecycle.Rule, error) {
	r := f.original
	value := func(i int) string { return strings.TrimSpace(f.inputs[i].Value()) }

	r.ID = value(fieldID)
	if r.ID == "" {
		return r, errors.New("le nom de la règle est obligatoire")
	}
	for _, id := range f.otherIDs {
		if id == r.ID {
			return r, fmt.Errorf("une règle %q existe déjà", r.ID)
		}
	}

	var days [fieldCount]int
	for i := fieldExpiration; i < fieldCount; i++ {
		if value(i) == "" {
			continue
		}
		n, err := strconv.Atoi(value(i))
		if err != nil || n <= 0 {
			return r, fmt.Errorf("%s : nombre de jours positif attendu", strings.ToLower(fieldLabels[i]))
		}
		days[i] = n
	}

	// Préfixe : on respecte le format de filtre existant (And si tags).
	prefix := value(fieldPrefix)
	r.Prefix = ""
	if r.RuleFilter.And.IsEmpty() {
		r.RuleFilter.Prefix = prefix
	} else {
		r.RuleFilter.And.Prefix = prefix
	}

	r.Expiration.Days = lifecycle.ExpirationDays(days[fieldExpiration])
	if days[fieldExpiration] > 0 {
		r.Expiration.Date = lifecycle.ExpirationDate{}
	}
	r.NoncurrentVersionExpiration.NoncurrentDays = lifecycle.ExpirationDays(days[fieldNoncurrent])

	if len(describeActions(r)) == 0 {
		return r, errors.New("la règle doit avoir au moins une action (un délai en jours)")
	}
	return r, nil
}

func (f *ruleForm) View() string {
	title := "Nouvelle règle"
	if f.index >= 0 {
		title = "Modifier la règle " + f.original.ID
	}
	var b strings.Builder
	b.WriteString(titleStyle.Render(title) + "\n\n")
	for i, in := range f.inputs {
		label := labelStyle
		if i == f.focus {
			label = sectionStyle
		}
		b.WriteString(label.Render(fieldLabels[i]) + "\n" + in.View() + "\n")
		if i == fieldPrefix {
			b.WriteString("\n")
		}
	}
	if kept := keptSettings(f.original); kept != "" {
		b.WriteString("\n" + hintStyle.Render("Conservé : "+kept) + "\n")
	}
	b.WriteString("\n")
	if f.err != "" {
		b.WriteString(errorStyle.Render(f.err) + "\n")
	}
	b.WriteString(hintStyle.Render("tab/↑/↓ : champ • enter : enregistrer • esc : annuler"))
	return popupStyle.Margin(0).Render(b.String())
}

// keptSettings résume les réglages de la règle que le formulaire n'édite pas.
func keptSettings(r lifecycle.Rule) string {
	var parts []string
	tags := r.RuleFilter.And.Tags
	if !r.RuleFilter.Tag.IsEmpty() {
		tags = append(tags, r.RuleFilter.Tag)
	}
	for _, t := range tags {
		parts = append(parts, "tag "+t.Key+"="+t.Value)
	}
	if !r.Expiration.IsDateNull() {
		parts = append(parts, "expiration le "+r.Expiration.Date.Format("02/01/2006"))
	}
	if !r.Transition.IsNull() {
		parts = append(parts, "transition vers "+r.Transition.StorageClass)
	}
	if !r.NoncurrentVersionTransition.IsStorageClassEmpty() {
		parts = append(parts, "transition des anciennes versions")
	}
	if !r.AbortIncompleteMultipartUpload.IsDaysNull() {
		parts = append(parts, "annulation des uploads incomplets")
	}
	if r.Expiration.IsDeleteMarkerExpirationEnabled() || !r.DelMarkerExpiration.IsNull() {
		parts = append(parts, "nettoyage des marqueurs de suppression")
	}
	return strings.Join(parts, ", ")
}
