# Bucky

Bucky est un client S3 en interface terminal (TUI), écrit en Go.

> ⚠️ **Projet généré par IA** : le code de ce projet a été généré avec l'aide d'une intelligence artificielle.

## Lancement

Démarrer un serveur S3 local (MinIO) :

```sh
docker compose up -d
```

Configurer la connexion dans `~/.config/bucky/config.cnf` (format [cnf](https://github.com/canonical/cnf)) :

```cnf
endpoint: "localhost:9000"
access-key: "VOTRE_CLE"
secret-key: "VOTRE_SECRET"
ssl: false
```

Chaque valeur peut être remplacée par une variable d'environnement : `BUCKY_ENDPOINT`, `BUCKY_ACCESS_KEY`, `BUCKY_SECRET_KEY`, `BUCKY_SSL`. `BUCKY_CONFIG` permet d'utiliser un autre fichier.

Lancer le client :

```sh
make tui
```

Prérequis : Go 1.27.5 (`gvm use go1.27.5`).

## Raccourcis

| Touche | Action |
|---|---|
| `enter` | Ouvrir le bucket sélectionné |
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
