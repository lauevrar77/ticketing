# Tests & qualité

Ce document décrit les **conditions de test** et de **mutation testing** du
projet, ainsi que la manière de les exécuter.

## Résumé des exigences

| Exigence | Outil | Seuil | Commande |
|---|---|---|---|
| Couverture de code | `go test -cover` | **100 %** des statements | `make test` |
| Test efficacy (mutants tués) | Gremlins | **100 %** | `make mutation` |
| Mutant coverage (mutants atteignables) | Gremlins | **100 %** | `make mutation` |
| Pipeline complet | — | — | `make ci` |

Aucun de ces seuils n'est négociable. **Aucun mutant ne peut être ignoré.**

## Couverture de code — `make test`

```bash
make test
# équivaut à :
go test ./... -covermode=atomic -coverprofile=coverage.out
./scripts/check-coverage.sh coverage.out
```

Le script `scripts/check-coverage.sh` lit les compteurs **bruts** du profil
(nombre de statements couverts / total) pour éviter les arrondis de
`go tool cover`, et **échoue** si le total n'est pas exactement 100 %.

### Périmètre de mesure

- Mesuré : `./...` (tous les packages applicatifs).
- **Exclu : le package `main`.** `main.go` se réduit à un unique appel
  `os.Exit(run(...))` ; la fonction `main()` n'est jamais exécutée par
  `go test`. Toute la logique testable vit dans `infrastructure/app` (et dans
  `run` de `main.go`, testé par `main_test.go`). Le script filtre les lignes de
  `main.go` dans le profil de couverture.
- Chaque package possède ses propres tests, donc la couverture « par défaut »
  (sans `-coverpkg`) suffit.
- Les tests d'intégration de `infrastructure/database` s'exécutent contre
  **SQLite et PostgreSQL**. PostgreSQL 15+ doit être disponible localement, avec
  une base `ticketing_test` (DSN surchargeable via `TEST_POSTGRES_DSN`).

### Conditions

1. **100 % des statements** couverts, sans exception.
2. Les tests doivent **vérifier le comportement** (assertions), pas seulement
   exécuter le code — sinon les mutants survivent (voir ci-dessous).
3. Les tests sont **déterministes** :
   - l'horloge est injectée (`func() time.Time`) et non `time.Now` direct ;
   - le générateur de jetons est injecté (`random.Generator`) ;
   - aucune dépendance à la date, au réseau ou à l'ordre d'exécution.
4. Chaque **branche d'erreur** (`if err != nil`, chemins d'échec) est couverte
   par un test qui force l'erreur (fake store/générateur, base fermée, etc.).
5. Toute nouvelle ligne de code de production arrive **avec son test**.

## Mutation testing — `make mutation`

```bash
make mutation
# équivaut à :
gremlins unleash --config=.gremlins.yaml --threshold-efficacy 100 --threshold-mcover 100
```

### Configuration (`.gremlins.yaml`)

- **Tous les mutateurs sont activés** (y compris ceux désactivés par défaut :
  `invert-assignments`, `invert-bitwise`, `invert-bwassign`, `invert-logical`,
  `invert-loopctrl`, `remove-self-assignments`).
- **`exclude-files: []`** : aucun fichier exclu.
- **Aucune directive d'ignore** dans le code.
- **Seuils à 100 %** d'efficacy et de mutant-coverage.

> ⚠️ **Piège de configuration** : dans le fichier `.gremlins.yaml`, les seuils
> sont exprimés en **fractions** (`1` = 100 %), tandis que les **flags CLI**
> `--threshold-efficacy` / `--threshold-mcover` sont en **pourcentages**
> (`100` = 100 %). Le `Makefile` force explicitement les flags CLI à `100`.

> ℹ️ `timeout-coefficient: 100` : chaque mutant recompile le paquet, ce qui peut
> dépasser le timeout par défaut (coefficient 5) et produire de faux
> `TIMED OUT`. Un coefficient généreux évite ces faux positifs.

### Définition des indicateurs

- **Test efficacy** = `KILLED / (KILLED + LIVED)` — proportion de mutants tués
  parmi ceux qui ont survécu ou été tués.
- **Mutant coverage** = `(KILLED + LIVED) / (KILLED + LIVED + NOT_COVERED)` —
  proportion de mutants atteints par au moins un test.
- Les mutants **NOT VIABLE** (code qui ne compile pas) sont exclus des calculs
  par Gremlins ; ce n'est pas un choix de notre part.
- Codes de sortie de Gremlins : `10` = efficacy sous le seuil, `11` = mutant
  coverage sous le seuil.

### Conditions

1. **100 % des mutants atteignables sont tués** (efficacy 100 %).
2. **100 % des mutants sont atteignables** (mutant coverage 100 %) : cela
   implique que le package `main` est lui aussi couvert par `main_test.go`.
3. **Aucun mutant n'est ignoré** : pas de suppression, pas d'exclusion de
   fichier, pas de désactivation de mutateur, pas d'annotiation d'ignore.
4. **Mutant équivalent** — un mutant sémantiquement identique au code original
   ne peut pas être tué par un test. La seule réponse autorisée est de
   **refactorer le code de production** pour éliminer le pattern à l'origine du
   mutant équivalent. Interdits : affaiblir un test, désactiver un mutateur,
   exclure un fichier, ignorer le mutant.
   - Exemple de pattern à éviter : mettre une condition directement dans une
     expression de `case` d'un `switch` (l'outil n'arrive alors pas à attribuer
     une couverture fine). Préférer des `if` successifs.

## Workflow recommandé avant de committer

```bash
make fmt
make vet
make ci        # test (couverture 100%) + mutation (100%) + check-arch
```

Si `make mutation` échoue sur un mutant **LIVED** : ajouter/renforcer un test,
ou refactorer le code. Ne jamais affaiblir un test ni ignorer le mutant.

## Outil

- **Gremlins** : <https://gremlins.dev> — installé via `make tools`
  (`go install github.com/go-gremlins/gremlins/cmd/gremlins@latest`).
- Vérifier l'installation : `gremlins --version`.
