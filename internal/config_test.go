package internal

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.cnf")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(envConfig, path)
}

func TestLoadConfigEndpoints(t *testing.T) {
	writeConfig(t, `# commentaire
default: "local"
endpoints:
    prod:
        endpoint: "s3.example.com"
        access-key: "AK1"
        secret-key: "SK1"
        ssl: true
        buckets: ["photos", "backups"]
    local:
        endpoint: "localhost:9000"
        access-key: "AK2"
        secret-key: "SK2"
`)
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	want := Config{
		Endpoints: []Endpoint{
			{Name: "prod", Endpoint: "s3.example.com", AccessKey: "AK1", SecretKey: "SK1", SSL: true,
				Buckets: []string{"photos", "backups"}},
			{Name: "local", Endpoint: "localhost:9000", AccessKey: "AK2", SecretKey: "SK2"},
		},
		Default: 1,
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

// L'ordre du fichier est l'ordre de navigation : il doit être conservé.
func TestLoadConfigKeepsOrder(t *testing.T) {
	var b strings.Builder
	b.WriteString("endpoints:\n")
	names := []string{"zeta", "alpha", "mid", "beta", "omega", "gamma"}
	for _, n := range names {
		b.WriteString("    " + n + ":\n        endpoint: \"x\"\n        access-key: \"a\"\n        secret-key: \"b\"\n")
	}
	writeConfig(t, b.String())
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	for i, ep := range cfg.Endpoints {
		if ep.Name != names[i] {
			t.Fatalf("ordre perdu : %d = %q, attendu %q", i, ep.Name, names[i])
		}
	}
	if cfg.Default != 0 {
		t.Fatalf("default = %d, attendu le premier", cfg.Default)
	}
}

func TestLoadConfigLegacyFormat(t *testing.T) {
	writeConfig(t, `endpoint: "localhost:9000"
access-key: "AK"
secret-key: "SK"
ssl: false
`)
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Endpoints) != 1 || cfg.Endpoints[0].Name != "default" || cfg.Endpoints[0].AccessKey != "AK" {
		t.Fatalf("got %+v", cfg)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	ep := func(body string) string { return "endpoints:\n    local:\n" + body }
	full := "        endpoint: \"x\"\n        access-key: \"a\"\n        secret-key: \"b\"\n"
	cases := map[string]string{
		"aucun endpoint":   `default: "x"`,
		"incomplet":        ep("        endpoint: \"x\"\n"),
		"clé inconnue":     ep(full + "        secret_key: \"typo\"\n"),
		"clé racine":       "endpoint: \"x\"\n" + ep(full),
		"clé racine typo":  "endpionts:\n    local:\n" + full,
		"syntaxe":          `endpoints "x"`,
		"mauvais type":     ep(full + "        ssl: \"oui\"\n"),
		"default inconnu":  "default: \"prod\"\n" + ep(full),
		"endpoints liste":  "endpoints: [\"x\"]",
		"buckets non list": ep(full + "        buckets: \"photos\"\n"),
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			writeConfig(t, content)
			if _, err := LoadConfig(); err == nil {
				t.Fatal("erreur attendue")
			}
		})
	}

	t.Setenv(envConfig, filepath.Join(t.TempDir(), "absent.cnf"))
	if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), "endpoints:") {
		t.Fatalf("le message doit donner un exemple : %v", err)
	}
}
