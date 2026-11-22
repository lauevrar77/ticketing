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
- **Deux backends** : SQLite (défaut) et PostgreSQL. Chaque backend fournit son
  propre jeu de requêtes concrètes via l'interface `database.Queries`
  (`infrastructure/database/queries.go`) : aucun dialecte, aucune réécriture de
  placeholders.
- **Architecture** : `controllers` → `services` → `models`, avec
  `infrastructure` pour les détails techniques et le composition root.
  Les dépendances pointent vers l'intérieur. Voir [ARCHITECTURE.md](ARCHITECTURE.md).
- **Vues** : `html/template` (SSR), templates dans `web/templates`.
- **Ressources** : tout est **vendoré** dans `web/static` — **jamais de CDN**.
  Tailwind (standalone CLI) et HTMX sont des fichiers locaux.
- **Pas de nouvelle dépendance** sans nécessité réelle (pas de sqlx, pas d'ORM).
- **Langue** : code et commentaires en anglais ou français (cohérent avec
  l'existant) ; documentation utilisateur en **français**.

## Commandes

```bash
make run        # lance l'application
make build      # compile dans bin/ticketing
make release    # publie une release GitHub à partir du tag git courant
make test       # tests + couverture (échoue si < 100%)
make mutation   # mutation testing (échoue si < 100% efficacy / coverage)
make check-arch # vérifie le sens des dépendances (go-arch-lint)
make ci         # test + mutation + check-arch
make tools      # installe gremlins et go-arch-lint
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

- **Nouvelle route** : `controllers/<domaine>/` + enregistrement dans
  `infrastructure/app/router.go`.
- **Nouvelle vue** : `web/templates/...`, puis `make tailwind`.
- **Nouvelle requête SQL** : méthode dans `infrastructure/database/queries.go`
  (interface), puis implémentation concrète dans `sqlite/queries.go` **et**
  `postgres/queries.go` (placeholders `?` vs `$1`). La méthode d'exécution va
  dans le fichier domaine de `infrastructure/database` (`ticket.go`,
  `operator.go`, `session.go`).
- **Nouveau schéma** : `Schema()` et `ColumnAdditions()` dans chaque backend
  (`sqlite/queries.go`, `postgres/queries.go`).
- **Nouveau champ de config** : `infrastructure/config/config.go` (+ valeurs par
  défaut et validation).
- **Nouveau port** : interface dans `services/ports.go`, implémentation dans
  `infrastructure/database`.

## Sécurité (état actuel, à préserver tant qu'aucune consigne ne dit le contraire)

Requêtes **paramétrées**, auto-échappement `html/template`, jeton public généré
avec `crypto/rand`, mots de passe hachés en **PBKDF2**, sessions opérateur en
base, protection **CSRF** maison, validation des entrées. Ces protections sont
des cibles d'exercices futurs : ne pas les renforcer spontanément.
