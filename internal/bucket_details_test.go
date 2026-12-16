package internal

import (
	"strings"
	"testing"

	"github.com/minio/minio-go/v7/pkg/lifecycle"
)

func TestDescribeRule(t *testing.T) {
	r := lifecycle.Rule{
		ID:     "logs",
		Status: "Enabled",
		RuleFilter: lifecycle.Filter{And: lifecycle.And{
			Prefix: "logs/",
			Tags:   []lifecycle.Tag{{Key: "env", Value: "dev"}},
		}},
		Expiration:                     lifecycle.Expiration{Days: 7},
		NoncurrentVersionExpiration:    lifecycle.NoncurrentVersionExpiration{NoncurrentDays: 1},
		AbortIncompleteMultipartUpload: lifecycle.AbortIncompleteMultipartUpload{DaysAfterInitiation: 2},
	}
	if got, want := describeFilter(r), "préfixe logs/ · tag env=dev"; got != want {
		t.Errorf("filtre = %q, attendu %q", got, want)
	}
	got := strings.Join(describeActions(r), " | ")
	want := "supprime les objets après 7 jours | supprime les anciennes versions après 1 jour | annule les uploads multipart incomplets après 2 jours"
	if got != want {
		t.Errorf("actions = %q\nattendu  %q", got, want)
	}
	if got := describeFilter(lifecycle.Rule{}); got != "tous les objets" {
		t.Errorf("filtre vide = %q", got)
	}
}

func TestSummarizePolicy(t *testing.T) {
	raw := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::b/*"]}]}`
	if got, want := summarizePolicy(raw), "Autorise tout le monde : s3:GetObject sur arn:aws:s3:::b/*"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
