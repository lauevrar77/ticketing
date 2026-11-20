#!/usr/bin/env bash
#
# Vérifie que la couverture de tests atteint exactement 100% à partir d'un
# profil de couverture Go (produit par `go test -coverprofile`).
#
# Le calcul se fait sur les compteurs bruts du profil (nombre de statements
# couverts / nombre total), ce qui évite les arrondis de `go tool cover`.
#
# Usage: scripts/check-coverage.sh [coverage.out]

set -euo pipefail

profile="${1:-coverage.out}"

if [[ ! -f "$profile" ]]; then
	echo "check-coverage: profil introuvable: $profile" >&2
	exit 1
fi

# Chaque ligne du profil (hors première ligne "mode: ...") a la forme :
#   fichier.go:debut.fin,debut.fin nombre_statements compteur
read -r covered total percentage <<<"$(awk '
	NR > 1 && $1 !~ /\/main\.go:/ {
		total += $2
		if ($3 + 0 > 0) {
			covered += $2
		}
	}
	END {
		pct = (total == 0) ? 0 : (covered / total) * 100
		printf "%d %d %.2f\n", covered, total, pct
	}
' "$profile")"

echo "check-coverage: ${covered}/${total} statements couverts (${percentage}%)"

if [[ "$total" -eq 0 ]]; then
	echo "check-coverage: aucun statement mesuré" >&2
	exit 1
fi

if [[ "$covered" -ne "$total" ]]; then
	echo "check-coverage: ÉCHEC - la couverture doit être de 100% (obtenu ${percentage}%)" >&2
	exit 1
fi

echo "check-coverage: OK - couverture 100%"
