package internal

import (
	"os"
	"path/filepath"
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

func clearEnv(t *testing.T) {
	for _, e := range []string{envEndpoint, envAccessKey, envSecretKey, envSSL} {
		t.Setenv(e, "")
	}
}

func TestLoadConfigFromFile(t *testing.T) {
	clearEnv(t)
	writeConfig(t, `# commentaire
endpoint: "s3.example.com"
access-key: "AK"
secret-key: "SK"
ssl: true
`)
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	want := Config{Endpoint: "s3.example.com", AccessKey: "AK", SecretKey: "SK", SSL: true}
	if cfg != want {
		t.Fatalf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadConfigEnvOverridesFile(t *testing.T) {
	clearEnv(t)
	writeConfig(t, `endpoint: "fichier:9000"
access-key: "AK"
secret-key: "SK"
`)
	t.Setenv(envEndpoint, "env:9000")
	t.Setenv(envSSL, "true")
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Endpoint != "env:9000" || !cfg.SSL || cfg.AccessKey != "AK" {
		t.Fatalf("got %+v", cfg)
	}
}

func TestLoadConfigEnvOnly(t *testing.T) {
	t.Setenv(envConfig, filepath.Join(t.TempDir(), "absent.cnf"))
	t.Setenv(envEndpoint, "localhost:9000")
	t.Setenv(envAccessKey, "AK")
	t.Setenv(envSecretKey, "SK")
	t.Setenv(envSSL, "")
	if _, err := LoadConfig(); err != nil {
		t.Fatal(err)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	clearEnv(t)
	cases := map[string]string{
		"incomplète":   `endpoint: "localhost:9000"`,
		"clé inconnue": "endpoint: \"x\"\naccess-key: \"a\"\nsecret-key: \"b\"\nsecret_key: \"typo\"",
		"syntaxe":      `endpoint "x"`,
		"mauvais type": "endpoint: \"x\"\naccess-key: \"a\"\nsecret-key: \"b\"\nssl: \"oui\"",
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
	_, err := LoadConfig()
	if err == nil || !strings.Contains(err.Error(), "access-key") {
		t.Fatalf("le message doit lister les champs manquants : %v", err)
	}
}
