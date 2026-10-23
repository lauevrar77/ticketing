# AGENTS.md

Guide destiné aux agents de code qui travaillent dans ce dépôt.

## Contexte & but

Application de **ticketing pédagogique** pour les cours donnés à l'**IFAPME de
Dinant**, à destination d'**étudiants en cybersécurité**. Objectif double :
illustrer une architecture **3 tiers / MVC** simple en Go **sans ORM**, et servir
de cible pour des exercices de sécurité.

## Règle n°1 : vulnérabilités volontaires

> Des **vulnérabilités seront ajoutées volontairement** dans le code au cours du
> développement (SQLi, XSS, IDOR, CSRF, jetons faibles, etc.).

- **Ne pas corriger** ces vulnérabilités, ni les signaler comme bugs, sans
  consigne explicite.
- **Ne pas durcir** la sécurité au-delà de ce qui est demandé dans la tâche
  courante.
- Si un code semble « sale » ou risqué, il peut l'être **exprès** : demander
  avant de « réparer ».

## Stack & conventions

- **Go** (module `osl.ifapme.be`), `net/http` + `ServeMux` (patterns Go ≥ 1.22).
- **Pas d'ORM** : SQL écrit à la main via `database/sql`.
- **Deux backends** : SQLite (défaut) et PostgreSQL, gérés par un **dialecte**
  (`internal/store/dialect.go`) qui abstrait marqueurs (`?` vs `$n`) et DDL.
- **Architecture** : `handler` (contrôleur) → `service` (métier) →
  `store` (données). `view` rend les templates.
- **Vues** : `html/template` (SSR), templates dans `web/templates`.
- **Ressources** : tout est **vendoré** dans `web/static` — **jamais de CDN**.
  Tailwind (standalone CLI) et HTMX sont des fichiers locaux.
- **Pas de nouvelle dépendance** sans nécessité réelle.
- **Langue** : code et commentaires en anglais ou français (cohérent avec
  l'existant) ; documentation utilisateur en **français**.

## Commandes

```bash
make run        # lance l'application
make build      # compile dans bin/ticketing
make test       # tests + couverture (échoue si < 100%)
make mutation   # mutation testing (échoue si < 100% efficacy / coverage)
make ci         # test + mutation
make tools      # installe gremlins
make tailwind   # régénère web/static/vendor/tailwind.css
```

Config : `config.yaml` (surchargable via `TICKETING_CONFIG`).

## Tests & qualité — règles non négociables

Voir **[TESTING.md](TESTING.md)** pour le détail. En résumé :

1. **Couverture de 100 %** des statements (package `main` exclu, voir TESTING.md)
   exigée par `make test`.
2. **Mutation testing à 100 %** d'efficacy et de mutant-coverage exigé par
   `make mutation`.
3. **Interdit** : ignorer un mutant, désactiver un mutateur, exécuter avec
   `--exclude-files`, ajouter une directive d'ignore, ou affaiblir un test.
4. **Tout code livré arrive avec ses tests** atteignant 100 % ; aucune dette de
   couverture.
5. **Pas de mutant équivalent toléré** : si un mutant survit, **refactorer le
   code de production**, jamais ajuster/affaiblir les tests.

## Où ajouter quoi

- **Nouvelle route** : `internal/handler/ticket.go` + enregistrement dans
  `Routes` (`internal/handler/handler.go`).
- **Nouvelle vue** : `web/templates/...`, puis `make tailwind`.
- **Nouvelle requête SQL** : `internal/store/sqlstore.go` avec marqueurs `?`,
  convertis via `dialect.Rebind`. Ne pas dupliquer SQLite/Postgres.
- **Nouveau schéma** : `internal/store/dialect.go` → `Schema()`.
- **Nouveau champ de config** : `internal/config/config.go` (+ valeurs par défaut
  et validation).

## Sécurité (état actuel, à préserver tant qu'aucune consigne ne dit le contraire)

Requêtes **paramétrées**, auto-échappement `html/template`, jeton public généré
avec `crypto/rand`, mots de passe hachés en **PBKDF2**, sessions opérateur en
base, protection **CSRF** maison, validation des entrées. Ces protections sont
des cibles d'exercices futurs : ne pas les renforcer spontanément.
