package internal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/canonical/go-cnf/cnfjson"
)

// Endpoint décrit un serveur S3 et les identifiants pour s'y connecter.
type Endpoint struct {
	Name      string   `json:"-"`
	Endpoint  string   `json:"endpoint"`
	AccessKey string   `json:"access-key"`
	SecretKey string   `json:"secret-key"`
	SSL       bool     `json:"ssl"`
	Buckets   []string `json:"buckets"` // si non vide : buckets affichés, sans les lister sur le serveur
}

// Config contient la liste des endpoints, dans l'ordre du fichier.
type Config struct {
	Endpoints []Endpoint
	Default   int // index de l'endpoint affiché au démarrage
}

// envConfig permet d'utiliser un autre fichier de configuration.
const envConfig = "BUCKY_CONFIG"

const exampleConfig = `default: "local"   # optionnel, sinon le premier

endpoints:
    local:
        endpoint: "localhost:9000"
        access-key: "VOTRE_CLE"
        secret-key: "VOTRE_SECRET"
        ssl: false
    prod:
        endpoint: "s3.example.com"
        access-key: "AUTRE_CLE"
        secret-key: "AUTRE_SECRET"
        ssl: true
        buckets: ["photos", "backups"]   # optionnel`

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

// LoadConfig lit et valide le fichier de configuration.
func LoadConfig() (Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("fichier de configuration absent.\n\nCrée %s :\n\n%s", path, exampleConfig)
	}
	if err != nil {
		return Config{}, err
	}
	cfg, err := parseConfig(data)
	if err != nil {
		return cfg, fmt.Errorf("%s : %w\n\nExemple :\n\n%s", path, err, exampleConfig)
	}
	return cfg, nil
}

// parseConfig décode un document cnf ; les clés inconnues sont refusées
// pour signaler les fautes de frappe.
func parseConfig(data []byte) (Config, error) {
	raw, err := cnfjson.ToJSON(data, nil)
	if err != nil {
		return Config{}, err
	}

	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return Config{}, err
	}

	// Ancien format : un seul endpoint décrit à la racine.
	if _, ok := top["endpoint"]; ok {
		ep, err := decodeEndpoint("default", raw)
		if err != nil {
			return Config{}, err
		}
		return Config{Endpoints: []Endpoint{ep}}, nil
	}

	var cfg Config
	var defaultName string
	for k, v := range top {
		switch k {
		case "endpoints":
			if cfg.Endpoints, err = decodeEndpoints(v); err != nil {
				return cfg, err
			}
		case "default":
			if err := json.Unmarshal(v, &defaultName); err != nil {
				return cfg, fmt.Errorf("default : %w", err)
			}
		default:
			return cfg, fmt.Errorf("clé inconnue %q", k)
		}
	}
	if len(cfg.Endpoints) == 0 {
		return cfg, errors.New("aucun endpoint défini (clé endpoints)")
	}
	if defaultName != "" {
		cfg.Default = -1
		for i, ep := range cfg.Endpoints {
			if ep.Name == defaultName {
				cfg.Default = i
			}
		}
		if cfg.Default < 0 {
			return cfg, fmt.Errorf("default : endpoint %q inconnu", defaultName)
		}
	}
	return cfg, nil
}

// decodeEndpoints lit la map des endpoints en conservant l'ordre du fichier,
// qui est aussi l'ordre de navigation dans l'interface.
func decodeEndpoints(raw json.RawMessage) ([]Endpoint, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, errors.New("endpoints : une map nom → endpoint est attendue")
	}
	var out []Endpoint
	seen := map[string]bool{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		name := tok.(string)
		var body json.RawMessage
		if err := dec.Decode(&body); err != nil {
			return nil, err
		}
		if seen[name] {
			return nil, fmt.Errorf("endpoint %q défini deux fois", name)
		}
		seen[name] = true
		ep, err := decodeEndpoint(name, body)
		if err != nil {
			return nil, err
		}
		out = append(out, ep)
	}
	return out, nil
}

func decodeEndpoint(name string, raw []byte) (Endpoint, error) {
	ep := Endpoint{Name: name}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&ep); err != nil {
		return ep, fmt.Errorf("endpoint %q : %w", name, err)
	}
	ep.Name = name
	if missing := ep.missing(); len(missing) > 0 {
		return ep, fmt.Errorf("endpoint %q : il manque %v", name, missing)
	}
	return ep, nil
}

func (e Endpoint) missing() []string {
	var out []string
	if e.Endpoint == "" {
		out = append(out, "endpoint")
	}
	if e.AccessKey == "" {
		out = append(out, "access-key")
	}
	if e.SecretKey == "" {
		out = append(out, "secret-key")
	}
	return out
}
