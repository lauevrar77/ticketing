# Architecture

Ce document décrit l'architecture logicielle du projet : les couches, le sens
des dépendances, le flux d'une requête et le fonctionnement des deux backends de
base de données.

## Principe directeur

Les dépendances pointent **vers l'intérieur** :

```
main
  └── infrastructure/app            (composition root)
        ├── controllers/*
        ├── services/*
        ├── infrastructure/database
        ├── infrastructure/security
        ├── infrastructure/view
        ├── infrastructure/config
        └── models

controllers/* ──► services/* ──► models
controllers/* ──► models
services/*    ──► models
utils         ──► (rien)
models        ──► (rien)
```

Règles :

- `models` ne dépend d'aucun package applicatif.
- `utils` ne dépend d'aucun package applicatif.
- `services` ne dépend jamais de `infrastructure`.
- `controllers` ne dépend jamais de `infrastructure`.
- `infrastructure/app` est le **seul composition root** : il connaît les types
  concrets et assemble l'application.
- `infrastructure/database` implémente les ports définis dans `services`.
- `infrastructure/view` implémente `controllers.Renderer`.
- `infrastructure/security` implémente les ports de hachage/jetons et le CSRF.

Ces règles sont vérifiées par [go-arch-lint](https://github.com/fe3dback/go-arch-lint)
via `.go-arch-lint.yml` et `make check-arch`.

> **Note sur `internal/`** : Go impose les frontières de package par le
> compilateur uniquement pour les dossiers `internal/`. En supprimant `internal/`,
> les frontières sont garanties par la convention et le linter, pas par le
> compilateur. C'est un choix pédagogique assumé.

## Couches

### `models/`

Entités métier pures : `Ticket`, `Status`, `Comment`, `Operator`, `Session`.
Aucun tag de persistance, aucun import de `database/sql`, aucune dépendance
technique. Les méthodes sont métier (`Status.Valid()`, `Session.Expired()`).

### `utils/`

Helpers génériques sans dépendance applicative (`EnvOr`).

### `services/`

Le package racine `services` contient les **ports** (interfaces) et les **erreurs
métier** :

- `TicketRepository`, `OperatorRepository`, `SessionRepository`
- `PasswordHasher`, `TokenGenerator`
- `ErrNotFound`, `ErrInvalidCredentials`, etc.

Les sous-packages implémentent la logique métier :

- `services/ticket` : création, lecture, mise à jour des tickets et commentaires.
- `services/auth` : connexion, déconnexion, résolution de session.
- `services/operator` : liste, création, activation/désactivation, mot de passe.

Ils importent `services` pour les ports, jamais l'inverse.

### `controllers/`

Le package racine `controllers` contient la base HTTP :

- `Base` : renderer, CSRF, logger, helper `Render`.
- `Renderer` : interface de rendu.
- `CSRF` : interface de protection CSRF.
- Helpers de contexte pour l'opérateur connecté.

Les sous-packages implémentent les contrôleurs par domaine :

- `controllers/ticket`, `controllers/auth`, `controllers/operator`,
  `controllers/account`.

Ils dépendent des interfaces de `services`, jamais des implémentations concrètes.

### `infrastructure/`

- `config/` : chargement YAML, valeurs par défaut, validation.
- `database/` : persistance SQL concrète (voir ci-dessous).
- `security/` : PBKDF2, jetons `crypto/rand`, CSRF.
- `view/` : chargement et rendu `html/template`.
- `app/` : ouverture de la base, migrations, seed, services, contrôleurs,
  routeur, serveur HTTP.

### `main.go`

Charge la configuration, crée le logger, appelle `infrastructure/app.Run`.
Le package `main` est exclu de la mesure de couverture (voir `TESTING.md`).

## Flux d'une requête

Exemple : `GET /tickets/{token}`.

1. `infrastructure/app/router.go` associe la route au contrôleur.
2. `controllers/ticket.ShowTicket` lit le jeton, appelle `TicketService.Get`.
3. `services/ticket` valide le jeton, appelle `TicketRepository.GetTicketByToken`.
4. `infrastructure/database.Store` exécute la requête concrète du backend
   (`sqlite.Queries` ou `postgres.Queries`).
5. Le store scanne la ligne, renvoie un `models.Ticket`.
6. Le contrôleur rend le template via `infrastructure/view`.

## Base de données : deux backends concrets

### Interface `Queries`

`infrastructure/database/queries.go` définit une interface qui expose les chaînes
SQL concrètes de chaque backend :

```go
type Queries interface {
	InsertTicket() string
	SelectTicketByToken() string
	// ...
	ColumnExists(table string) string
	ColumnAdditions() []ColumnAddition
	Schema() []string
}
```

### Implémentations

- `infrastructure/database/sqlite/queries.go` : placeholders `?`,
  `AUTOINCREMENT`, `DATETIME`, `BOOLEAN`.
- `infrastructure/database/postgres/queries.go` : placeholders `$1`, `BIGSERIAL`,
  `TIMESTAMPTZ`, `BOOLEAN`.

Aucune fonction de réécriture de placeholders, aucun dialecte : chaque backend
fournit son SQL.

### Store partagé

`database.Store` contient le pool `*sql.DB` et le jeu `Queries`. Il exécute les
requêtes sans les transformer. Les scans sont regroupés par domaine :

- `ticket.go` : tickets, commentaires, `scanTicket`, `scanComment`.
- `operator.go` : opérateurs, `scanOperator`.
- `session.go` : sessions, `scanSession`.
- `migrate.go` : migrations via `Schema()` et `ColumnAdditions()`.

### Types idiomatiques

Les drivers `modernc.org/sqlite` et `pgx` acceptent `time.Time` et `bool` en
paramètres et savent les relire. Le store passe donc directement les types Go :

| Concept | SQLite | PostgreSQL |
|---|---|---|
| Date/heure | `DATETIME` | `TIMESTAMPTZ` |
| Booléen | `BOOLEAN` | `BOOLEAN` |
| Identifiant auto | `INTEGER PRIMARY KEY AUTOINCREMENT` | `BIGSERIAL` |

### Tests

Les tests d'intégration de `infrastructure/database` s'exécutent contre les deux
backends :

- SQLite : base temporaire par test.
- PostgreSQL : base `ticketing_test`, un schéma unique par test, supprimé à la
  fin. DSN surchargeable via `TEST_POSTGRES_DSN`.

## Ajouter un domaine

1. Modèles dans `models/`.
2. Ports dans `services/ports.go` et erreurs dans `services/errors.go`.
3. Logique métier dans `services/<domaine>/`.
4. Base HTTP dans `controllers/<domaine>/`.
5. Persistance dans `infrastructure/database/<domaine>.go` + requêtes concrètes
   dans `sqlite/queries.go` et `postgres/queries.go`.
6. Câblage dans `infrastructure/app/` (services, contrôleurs, routes).
7. Tests de chaque couche, avec 100 % de couverture et de mutation testing.
8. `make check-arch` pour vérifier le sens des dépendances.
