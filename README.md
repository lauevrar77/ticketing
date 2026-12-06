# Ticketing — app pédagogique (IFAPME Dinant)

Système de ticketing minimaliste écrit en **Go**, servant de support de cours aux
étudiants en **cybersécurité**. L'application est volontairement simple et sans
ORM, avec une architecture **3 tiers / MVC**. Des **vulnérabilités seront
ajoutées volontairement** au fil du cours : ce dépôt n'est pas, et ne doit pas
devenir, une application de production.

> ⚠️ **Avertissement** : projet pédagogique. La sécurité de base est correcte
> pour l'instant (requêtes paramétrées, échappement des templates, CSRF, jetons
> non devinables, mots de passe hachés PBKDF2, sessions), mais elle sera dégradée
> à des fins d'exercice. Ne jamais déployer en production.

## Fonctionnalités

Implémenté dans cette première itération :

- **Créer un ticket** publiquement (`GET /tickets/new`, `POST /tickets`).
- **Suivre un ticket** via son **URL privée** non devinable
  (`GET /tickets/{token}`), avec l'**historique des commentaires** (statut et
  date de chaque intervention).
- **Connexion opérateur** (`GET /login`, `POST /login`, `POST /logout`) : les
  opérateurs s'authentifient avec un email et un mot de passe (haché PBKDF2).
- **Espace technicien** : un opérateur connecté peut **lister** tous les tickets
  (`GET /tickets`) et **modifier** leur **statut** en l'accompagnant d'un
  **commentaire** obligatoire (`GET`/`POST /tickets/{token}/edit`).
- **Gestion des opérateurs** (tous les opérateurs connectés) :
  - **lister** les opérateurs (`GET /operators`) ;
  - **créer** un opérateur (`GET`/`POST /operators`) — un **mot de passe est
    généré** et affiché une seule fois ;
  - **désactiver / réactiver** un opérateur
    (`POST /operators/{id}/deactivate|activate`) — la désactivation de soi-même
    est refusée ;
  - **changer son mot de passe** (`GET`/`POST /account/password`).
- **Persistance** en base (SQLite par défaut, PostgreSQL en option).

Prévu ensuite :

- Liste des tickets **filtrée par statut**.
- Ajout (contrôlé) de vulnérabilités : SQLi, XSS, IDOR, CSRF, jeton faible, etc.

## Vulnérabilités (documentation pédagogique)

Des vulnérabilités sont **ajoutées volontairement** à des fins d'exercice. Elles
sont documentées (définition, exploitation, impact, remédiation) dans
[`docs/vulnerabilities/`](docs/vulnerabilities/README.md), avec un scénario
guidé pas à pas dans
[`docs/vulnerabilities/tutorial.md`](docs/vulnerabilities/tutorial.md).

## Architecture (3 tiers / MVC)

```
Controller   controllers/             → parse la requête, appelle le service, rend la vue
Service      services/                → règles métier (validation, jeton public)
Data         infrastructure/database/ → SQL brut via database/sql, sans ORM
             ├── sqlite/              → requêtes concrètes SQLite (?)
             └── postgres/            → requêtes concrètes PostgreSQL ($n)
View         infrastructure/view/     → templates HTML (html/template), rendu serveur
Web          web/                     → templates + ressources statiques vendorées
```

- **Routeur** : `net/http` + `ServeMux` (patterns méthode + variables, Go ≥ 1.22).
- **Base de données** : `database/sql`, SQL à la main. Chaque backend fournit son
  propre jeu de requêtes concrètes via l'interface `database.Queries` : aucun
  dialecte, aucune réécriture de placeholders.
- **Front** : HTML rendu côté serveur, style **Tailwind CSS**, interactions
  **HTMX** (vendorées localement) et un peu de JavaScript vanilla.
- **Dépendances** : elles pointent vers l'intérieur (`controllers` → `services`
  → `models`). Voir [ARCHITECTURE.md](ARCHITECTURE.md).

## Prérequis

- **Go** 1.27+ (testé avec 1.27.3).
- **Tailwind CSS standalone CLI** v3.4.17 — uniquement pour régénérer le CSS
  vendoré (aucun Node.js requis).
- **Gremlins** — pour le mutation testing (voir ci-dessous).
- **go-arch-lint** — pour vérifier le sens des dépendances (voir ci-dessous).
- **PostgreSQL** — pour les tests d'intégration (base `ticketing_test`).

## Démarrage rapide

```bash
# dépendances
go mod download

# (optionnel) créer le dossier de données SQLite
mkdir -p data

# lancer l'application (config.yaml par défaut, SQLite)
make run
```

L'application écoute sur `http://localhost:8080`.

1. Ouvrir `http://localhost:8080/tickets/new`.
2. Remplir le formulaire et créer le ticket.
3. Vous êtes redirigé vers `http://localhost:8080/tickets/<jeton>` : **conservez
   cette URL**, elle est le seul moyen de suivre le ticket.

Côté support : ouvrir `http://localhost:8080/login` et se connecter avec
l'opérateur initial (voir *seed* ci-dessous), puis gérer les tickets depuis
`http://localhost:8080/tickets`.

## Configuration

La configuration se trouve dans `config.yaml` (chemin surchargeable via la
variable d'environnement `TICKETING_CONFIG`).

```yaml
server:
  addr: ":8080"

database:
  driver: "sqlite"            # sqlite (défaut) ou postgres
  sqlite:
    path: "data/ticketing.db"
  postgres:
    dsn: "postgres://ticketing:ticketing@localhost:5432/ticketing?sslmode=disable"

logging:
  level: "info"

auth:
  session_ttl: "24h"          # durée de vie d'une session opérateur
  seed:                       # opérateur créé si la table operators est vide
    email: "operateur@ifapme.be"
    password: "password"
    first_name: "Opérateur"
    last_name: "Défaut"
```

### Opérateur initial (seed)

Pour permettre la première connexion, l'application crée **un opérateur initial**
au démarrage **si aucun opérateur n'existe** encore, à partir de `auth.seed`. Les
identifiants par défaut sont `operateur@ifapme.be` / `password` : à changer dès
que possible. Les opérateurs suivants se créent depuis l'interface
(`/operators/new`), avec un mot de passe généré affiché une seule fois.

### Basculer sur PostgreSQL

1. Définir `database.driver: postgres` et la bonne `dsn`.
2. Relancer : les tables sont créées automatiquement au démarrage.

## Ressources vendorées

Toutes les ressources sont servies localement, jamais depuis un CDN :

| Ressource | Version | Fichier |
|---|---|---|
| Tailwind CSS | v3.4.17 (standalone CLI) | `web/static/vendor/tailwind.css` |
| HTMX | 2.0.4 | `web/static/vendor/htmx.min.js` |
| JS vanilla | — | `web/static/app.js` |

Régénérer le CSS après une modification des templates :

```bash
make tailwind
```

Cette cible requiert le binaire `tailwindcss` (standalone CLI) dans le `PATH`.
Téléchargement : <https://github.com/tailwindlabs/tailwindcss/releases/tag/v3.4.17>
(prendre `tailwindcss-linux-x64`, puis `chmod +x` et placer dans le `PATH`).

## Tests & qualité

voir **[TESTING.md](TESTING.md)** pour les conditions détaillées.

```bash
make test       # tests + couverture, échoue si < 100%
make mutation   # mutation testing Gremlins (100% efficacy, 100% mutant coverage)
make ci         # test puis mutation
```

## Outils de développement

### Gremlins (mutation testing)

Installation :

```bash
# via le Makefile
make tools

# ou directement
go install github.com/go-gremlins/gremlins/cmd/gremlins@latest
```

Le binaire est installé dans `$(go env GOBIN)` (ou `$(go env GOPATH)/bin` si
`GOBIN` n'est pas défini). Assurez-vous que ce dossier est dans votre `PATH`, ou
laissez le `Makefile` résoudre automatiquement le chemin (`make mutation`).

Vérification :

```bash
gremlins --version
```

Alternative (non retenue par défaut) : binaire précompilé (`.deb`/`.rpm`),
`brew install gremlins` (macOS), ou image Docker
`gogremlins/gremlins`.

## Commandes Make

| Commande | Description |
|---|---|
| `make run` | démarre l'application |
| `make build` | compile le binaire dans `bin/ticketing` |
| `make release` | construit et publie une release GitHub à partir du tag git courant |
| `make test` | tests + couverture (100 % exigé) |
| `make mutation` | mutation testing (100 % exigé) |
| `make check-arch` | vérifie le sens des dépendances (go-arch-lint) |
| `make ci` | `test` + `mutation` + `check-arch` |
| `make tools` | installe les outils de dev (gremlins, go-arch-lint) |
| `make tailwind` | régénère le CSS Tailwind vendoré |
| `make fmt` / `make vet` / `make tidy` | formatage / analyse / go.mod |

## Release

La cible `make release` s'appuie sur le **tag git courant** (tag exact sur
`HEAD`). Elle compile un binaire Linux/amd64 statique, prépare une archive avec
le binaire, les templates et ressources statiques de `web/`, la configuration et
un dossier `data/` vide, puis publie le tout via GitHub CLI.

```bash
# 1. créer le tag annoté sur HEAD
git tag -a v0.1.1 -m "v0.1.1"

# 2. pousser le commit et le tag
git push origin main
git push origin v0.1.1

# 3. construire et publier la release
make release TAG=v0.1.1

# ou tester le packaging sans publier
DRY_RUN=1 ./scripts/release.sh v0.1.1
```

Le binaire charge ses templates via `os.DirFS("web")` : le dossier `web/` doit
donc rester **à côté du binaire**. L'archive extraite contient :

```text
ticketing-v0.1.1-linux-amd64/
├── ticketing
├── config.yaml
├── README.md
├── data/
└── web/
    ├── templates/
    └── static/
```

Utilisation :

```bash
tar -xzf ticketing-v0.1.1-linux-amd64.tar.gz
cd ticketing-v0.1.1-linux-amd64
./ticketing
```

## Structure du projet

```
.
├── main.go                     # point d'entrée (délègue à infrastructure/app)
├── config.yaml
├── Makefile
├── .gremlins.yaml              # config mutation testing
├── .go-arch-lint.yml           # config vérification des dépendances
├── models/                     # entités (Ticket, Status, Comment, Operator, Session)
├── utils/                      # helpers génériques (EnvOr)
├── services/                   # ports + erreurs métier
│   ├── ticket/                 # logique métier des tickets
│   ├── auth/                   # authentification et sessions
│   └── operator/               # gestion des opérateurs
├── controllers/                # base HTTP + interfaces (Renderer, CSRF)
│   ├── ticket/                 # contrôleur des tickets
│   ├── auth/                   # contrôleur de connexion
│   ├── operator/               # contrôleur des opérateurs
│   └── account/                # contrôleur du compte
├── infrastructure/
│   ├── app/                    # composition root (assemblage & démarrage)
│   ├── config/                 # chargement de la config YAML
│   ├── database/               # persistance SQL partagée
│   │   ├── sqlite/             # requêtes + schéma SQLite
│   │   └── postgres/           # requêtes + schéma PostgreSQL
│   ├── security/               # PBKDF2, jetons aléatoires, CSRF
│   └── view/                   # rendu des templates
├── web/
│   ├── templates/              # vues HTML (dont auth/ pour la connexion)
│   └── static/                 # ressources vendorées + templates Tailwind
└── scripts/check-coverage.sh   # garde-fou couverture 100%
```
