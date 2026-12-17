<p align="center">
  <img src="assets/logo.png" alt="Bucky" width="200">
</p>

# Bucky

Bucky est un client S3 en interface terminal (TUI), écrit en Go.

## Lancement

Démarrer un serveur S3 local (MinIO) :

```sh
docker compose up -d
```

Configurer les endpoints dans `~/.config/bucky/config.cnf` (format [cnf](https://github.com/canonical/cnf)) :

```cnf
default: "local"   # optionnel : endpoint affiché au démarrage (sinon le premier)

endpoints:
    local:
        endpoint: "localhost:9000"
        access-key: "minioadmin"
        secret-key: "minioadmin"
        ssl: false
    prod:
        endpoint: "s3.example.com"
        access-key: "VOTRE_CLE"
        secret-key: "VOTRE_SECRET"
        ssl: true
        buckets: ["photos", "backups"]   # optionnel
```

Les endpoints apparaissent en onglets, dans l'ordre du fichier ; `shift+tab` passe directement à l'endpoint suivant ; `tab` ouvre une fenêtre pour en choisir un (`↑`/`↓` puis `enter`, ou directement son numéro `1`-`9`). Avec `buckets`, seuls ces buckets sont affichés (utile quand les identifiants n'ont pas le droit de lister les buckets) et la création/suppression de buckets est désactivée.

L'ancien format (un seul endpoint à la racine du fichier) reste accepté. `BUCKY_CONFIG` permet d'utiliser un autre fichier.

Lancer le client :

```sh
make tui
```

Prérequis : Go 1.27.5 (`gvm use go1.27.5`).

## Raccourcis

| Touche | Action |
|---|---|
| `enter` | Ouvrir le bucket sélectionné |
| `tab` | Choisir l'endpoint |
| `shift+tab` | Passer à l'endpoint suivant |
| `a` | Créer un bucket (`enter` valide, `esc` annule) |
| `esc` / `backspace` | Revenir à la liste des buckets |
| `u` | (Dans un bucket) Uploader un fichier local |
| `t` | (Dans un bucket) Télécharger le fichier sélectionné dans `~/Downloads` |
| `d` | Supprimer le bucket ou le fichier sélectionné (confirmation `y`/`o`/`enter`, annulation `n`/`esc`) |
| `/` | Filtrer |
| `p` | Éditer le lifecycle du bucket (voir ci-dessous) |
| `q` / `ctrl+c` | Quitter |

### Éditeur de lifecycle (`p`)

Liste les règles du bucket, avec la policy d'accès rappelée en bas (lecture seule).

| Touche | Action |
|---|---|
| `↑` / `↓` | Sélectionner une règle |
| `a` | Ajouter une règle |
| `enter` / `e` | Modifier la règle sélectionnée |
| `espace` | Activer / désactiver la règle |
| `d` | Supprimer la règle (avec confirmation) |
| `esc` | Revenir à la liste des buckets |

Le formulaire édite le nom, le préfixe ciblé, la suppression des objets et celle des anciennes versions après N jours (`tab` pour changer de champ). Les autres réglages d'une règle (tags, transitions…) sont conservés tels quels.
