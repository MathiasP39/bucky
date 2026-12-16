package internal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/canonical/go-cnf/cnfjson"
)

// Config contient les paramètres de connexion au serveur S3.
type Config struct {
	Endpoint  string `json:"endpoint"`
	AccessKey string `json:"access-key"`
	SecretKey string `json:"secret-key"`
	SSL       bool   `json:"ssl"`
}

// Variables d'environnement reconnues ; elles priment sur le fichier.
const (
	envConfig    = "BUCKY_CONFIG" // chemin d'un autre fichier de config
	envEndpoint  = "BUCKY_ENDPOINT"
	envAccessKey = "BUCKY_ACCESS_KEY"
	envSecretKey = "BUCKY_SECRET_KEY"
	envSSL       = "BUCKY_SSL"
)

const exampleConfig = `endpoint: "localhost:9000"
access-key: "VOTRE_CLE"
secret-key: "VOTRE_SECRET"
ssl: false`

// ConfigPath renvoie le chemin du fichier de configuration :
// $BUCKY_CONFIG, sinon ~/.config/bucky/config.cnf.
func ConfigPath() (string, error) {
	if p := os.Getenv(envConfig); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "bucky", "config.cnf"), nil
}

// LoadConfig lit le fichier de configuration (s'il existe) puis applique
// les variables d'environnement.
func LoadConfig() (Config, error) {
	var cfg Config
	path, err := ConfigPath()
	if err != nil {
		return cfg, err
	}

	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if cfg, err = parseConfig(data); err != nil {
			return cfg, fmt.Errorf("%s : %w", path, err)
		}
	case errors.Is(err, os.ErrNotExist):
		// Pas de fichier : la configuration peut venir de l'environnement.
	default:
		return cfg, err
	}

	if err := applyEnv(&cfg); err != nil {
		return cfg, err
	}
	if missing := cfg.missing(); len(missing) > 0 {
		return cfg, fmt.Errorf("configuration incomplète, il manque : %v\n\n"+
			"Crée le fichier %s :\n\n%s\n\n"+
			"ou définis les variables %s, %s, %s (et %s).",
			missing, path, exampleConfig, envEndpoint, envAccessKey, envSecretKey, envSSL)
	}
	return cfg, nil
}

// parseConfig décode un document cnf ; les clés inconnues sont refusées
// pour signaler les fautes de frappe.
func parseConfig(data []byte) (Config, error) {
	var cfg Config
	raw, err := cnfjson.ToJSON(data, nil)
	if err != nil {
		return cfg, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func applyEnv(cfg *Config) error {
	for env, field := range map[string]*string{
		envEndpoint:  &cfg.Endpoint,
		envAccessKey: &cfg.AccessKey,
		envSecretKey: &cfg.SecretKey,
	} {
		if v := os.Getenv(env); v != "" {
			*field = v
		}
	}
	if v := os.Getenv(envSSL); v != "" {
		ssl, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("%s : valeur booléenne attendue, reçu %q", envSSL, v)
		}
		cfg.SSL = ssl
	}
	return nil
}

func (c Config) missing() []string {
	var out []string
	if c.Endpoint == "" {
		out = append(out, "endpoint")
	}
	if c.AccessKey == "" {
		out = append(out, "access-key")
	}
	if c.SecretKey == "" {
		out = append(out, "secret-key")
	}
	return out
}
