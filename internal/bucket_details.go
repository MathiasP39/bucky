package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/dustin/go-humanize"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/lifecycle"
)

// bucketDetailsMsg porte le lifecycle et la policy d'accès d'un bucket.
type bucketDetailsMsg struct {
	bucket    string
	lifecycle *lifecycle.Configuration // nil si aucune règle
	lcErr     error
	policy    string // vide si aucune policy
	policyErr error
}

func loadBucketDetails(client *minio.Client, bucket string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		msg := bucketDetailsMsg{bucket: bucket}
		msg.lifecycle, msg.lcErr = client.GetBucketLifecycle(ctx, bucket)
		if minio.ToErrorResponse(msg.lcErr).Code == "NoSuchLifecycleConfiguration" {
			msg.lifecycle, msg.lcErr = nil, nil
		}
		msg.policy, msg.policyErr = client.GetBucketPolicy(ctx, bucket)
		return msg
	}
}

var (
	sectionStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))
	ruleIDStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	enabledStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	disabledStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	actionStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	secondaryStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("7"))
)

func renderRule(r lifecycle.Rule) string {
	status := enabledStyle.Render("● active")
	if r.Status != "Enabled" {
		status = disabledStyle.Render("○ désactivée")
	}
	id := r.ID
	if id == "" {
		id = "(sans nom)"
	}

	var b strings.Builder
	b.WriteString(ruleIDStyle.Render(id) + "  " + status + "\n")
	b.WriteString("  Cible : " + describeFilter(r) + "\n")
	actions := describeActions(r)
	if len(actions) == 0 {
		actions = []string{"aucune action"}
	}
	for _, a := range actions {
		b.WriteString(actionStyle.Render("  → "+a) + "\n")
	}
	return b.String()
}

func describeFilter(r lifecycle.Rule) string {
	f := r.RuleFilter
	prefix := f.Prefix
	if prefix == "" {
		prefix = f.And.Prefix
	}
	if prefix == "" {
		prefix = r.Prefix // ancien format, sans Filter
	}

	var parts []string
	if prefix != "" {
		parts = append(parts, "préfixe "+prefix)
	}
	tags := f.And.Tags
	if !f.Tag.IsEmpty() {
		tags = append(tags, f.Tag)
	}
	for _, t := range tags {
		parts = append(parts, "tag "+t.Key+"="+t.Value)
	}
	if n := max(f.ObjectSizeGreaterThan, f.And.ObjectSizeGreaterThan); n > 0 {
		parts = append(parts, "taille > "+humanize.IBytes(uint64(n)))
	}
	if n := max(f.ObjectSizeLessThan, f.And.ObjectSizeLessThan); n > 0 {
		parts = append(parts, "taille < "+humanize.IBytes(uint64(n)))
	}
	if len(parts) == 0 {
		return "tous les objets"
	}
	return strings.Join(parts, " · ")
}

func describeActions(r lifecycle.Rule) []string {
	var out []string
	e := r.Expiration
	switch {
	case !e.IsDaysNull():
		out = append(out, fmt.Sprintf("supprime les objets après %s", days(int(e.Days))))
	case !e.IsDateNull():
		out = append(out, "supprime les objets le "+e.Date.Format("02/01/2006"))
	}
	if e.IsDeleteMarkerExpirationEnabled() {
		out = append(out, "nettoie les marqueurs de suppression orphelins")
	}
	if bool(e.DeleteAll) {
		out = append(out, "supprime aussi toutes les versions")
	}
	if t := r.Transition; !t.IsNull() {
		when := "après " + days(int(t.Days))
		if !t.IsDateNull() {
			when = "le " + t.Date.Format("02/01/2006")
		}
		out = append(out, "déplace vers "+t.StorageClass+" "+when)
	}
	if n := r.NoncurrentVersionExpiration; !n.IsDaysNull() {
		out = append(out, "supprime les anciennes versions après "+days(int(n.NoncurrentDays))+keep(n.NewerNoncurrentVersions))
	}
	if n := r.NoncurrentVersionTransition; !n.IsStorageClassEmpty() {
		out = append(out, "déplace les anciennes versions vers "+n.StorageClass+" après "+days(int(n.NoncurrentDays)))
	}
	if a := r.AbortIncompleteMultipartUpload; !a.IsDaysNull() {
		out = append(out, "annule les uploads multipart incomplets après "+days(int(a.DaysAfterInitiation)))
	}
	if d := r.DelMarkerExpiration; !d.IsNull() {
		out = append(out, "supprime les marqueurs de suppression après "+days(d.Days))
	}
	return out
}

func days(n int) string {
	if n == 1 {
		return "1 jour"
	}
	return fmt.Sprintf("%d jours", n)
}

func keep(n int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(" (garde les %d plus récentes)", n)
}

// summarizePolicy résume chaque statement d'une policy IAM sur une ligne.
func summarizePolicy(raw string) string {
	var p struct {
		Statement []struct {
			Effect    string
			Principal any
			Action    any
			Resource  any
		}
	}
	if err := json.Unmarshal([]byte(raw), &p); err != nil || len(p.Statement) == 0 {
		return raw
	}
	var lines []string
	for _, s := range p.Statement {
		effect := "Autorise"
		if s.Effect == "Deny" {
			effect = "Refuse"
		}
		lines = append(lines, fmt.Sprintf("%s %s : %s sur %s",
			effect, principal(s.Principal), flatten(s.Action), flatten(s.Resource)))
	}
	return strings.Join(lines, "\n")
}

func principal(v any) string {
	if m, ok := v.(map[string]any); ok {
		v = m["AWS"]
	}
	if s := flatten(v); s != "*" {
		return s
	}
	return "tout le monde"
}

// flatten met à plat une valeur JSON qui peut être une chaîne ou un tableau.
func flatten(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case []any:
		parts := make([]string, len(v))
		for i, x := range v {
			parts[i] = fmt.Sprint(x)
		}
		return strings.Join(parts, ", ")
	}
	return "?"
}
