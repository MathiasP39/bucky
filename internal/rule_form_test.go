package internal

import (
	"testing"

	"github.com/minio/minio-go/v7/pkg/lifecycle"
)

func submit(t *testing.T, f *ruleForm) (lifecycle.Rule, bool) {
	t.Helper()
	_, rule, saved, _ := f.Update(press("enter"))
	return rule, saved
}

func TestRuleFormNew(t *testing.T) {
	f, _ := newRuleForm([]lifecycle.Rule{{ID: "existante"}}, -1)

	f.inputs[fieldID].SetValue("existante")
	f.inputs[fieldExpiration].SetValue("30")
	if _, saved := submit(t, f); saved || f.err == "" {
		t.Fatal("un nom déjà pris doit être refusé")
	}

	f.inputs[fieldID].SetValue("purge")
	f.inputs[fieldExpiration].SetValue("")
	if _, saved := submit(t, f); saved {
		t.Fatal("une règle sans action doit être refusée")
	}

	f.inputs[fieldExpiration].SetValue("-3")
	if _, saved := submit(t, f); saved {
		t.Fatal("un nombre de jours négatif doit être refusé")
	}

	f.inputs[fieldPrefix].SetValue("temp/")
	f.inputs[fieldExpiration].SetValue("30")
	rule, saved := submit(t, f)
	if !saved || rule.ID != "purge" || rule.Status != "Enabled" ||
		rule.RuleFilter.Prefix != "temp/" || rule.Expiration.Days != 30 {
		t.Fatalf("règle inattendue : %+v (err %q)", rule, f.err)
	}
}

func TestRuleFormEditKeepsUnknownSettings(t *testing.T) {
	original := lifecycle.Rule{
		ID:     "logs",
		Status: "Disabled",
		RuleFilter: lifecycle.Filter{And: lifecycle.And{
			Prefix: "logs/",
			Tags:   []lifecycle.Tag{{Key: "env", Value: "dev"}},
		}},
		Expiration: lifecycle.Expiration{Days: 7},
		Transition: lifecycle.Transition{StorageClass: "GLACIER", Days: 3},
	}
	f, _ := newRuleForm([]lifecycle.Rule{original}, 0)
	if f.inputs[fieldPrefix].Value() != "logs/" || f.inputs[fieldExpiration].Value() != "7" {
		t.Fatal("le formulaire doit être prérempli")
	}
	f.inputs[fieldPrefix].SetValue("archives/")
	f.inputs[fieldExpiration].SetValue("")
	rule, saved := submit(t, f)
	if !saved {
		t.Fatalf("refusé : %s", f.err)
	}
	if rule.RuleFilter.And.Prefix != "archives/" || len(rule.RuleFilter.And.Tags) != 1 ||
		rule.Transition.StorageClass != "GLACIER" || rule.Status != "Disabled" || rule.Expiration.Days != 0 {
		t.Fatalf("réglages non conservés : %+v", rule)
	}
}
