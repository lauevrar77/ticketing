#!/usr/bin/env bash
#
# Construit et publie une release GitHub à partir d'un tag git.
#
# L'archive contient le binaire, les templates et ressources statiques du
# dossier web/, la configuration et un dossier data/ vide. Le binaire charge
# en effet ses templates via os.DirFS("web") : le dossier web/ doit donc se
# trouver à côté du binaire.
#
# Usage :
#   ./scripts/release.sh v0.1.1
#
# Le tag doit exister, pointer sur HEAD, et HEAD doit être poussé sur origin.

set -euo pipefail

DRY_RUN="${DRY_RUN:-0}"

TAG="${1:-}"
if [[ -z "$TAG" ]]; then
  echo "usage: $0 <tag>" >&2
  exit 1
fi

if [[ ! "$TAG" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "tag invalide: $TAG (format attendu: vX.Y.Z)" >&2
  exit 1
fi

ROOT="$(git rev-parse --show-toplevel)"
cd "$ROOT"

if ! command -v gh >/dev/null 2>&1; then
  echo "gh (GitHub CLI) est requis" >&2
  exit 1
fi
if ! gh auth status >/dev/null 2>&1; then
  echo "gh n'est pas authentifié; lancez 'gh auth login'" >&2
  exit 1
fi

if [[ -n "$(git status --porcelain)" ]]; then
  echo "arbre de travail non propre; committez ou stash ez avant la release" >&2
  git status --short >&2
  exit 1
fi

if ! git rev-parse "$TAG" >/dev/null 2>&1; then
  echo "tag $TAG inexistant; créez-le avec: git tag -a $TAG -m '$TAG'" >&2
  exit 1
fi

if [[ "$(git rev-parse "$TAG^{commit}")" != "$(git rev-parse HEAD)" ]]; then
  echo "le tag $TAG ne pointe pas sur HEAD" >&2
  exit 1
fi

BRANCH="$(git rev-parse --abbrev-ref HEAD)"
if [[ "$BRANCH" != "HEAD" ]] && git rev-parse --verify "origin/$BRANCH" >/dev/null 2>&1; then
  if [[ "$(git rev-parse HEAD)" != "$(git rev-parse "origin/$BRANCH")" ]]; then
    echo "HEAD n'est pas poussé sur origin/$BRANCH" >&2
    exit 1
  fi
fi

if gh release view "$TAG" >/dev/null 2>&1; then
  echo "la release $TAG existe déjà" >&2
  exit 1
fi

# Pousse le tag s'il n'est pas déjà sur origin. Si le tag distant pointe sur un
# autre commit, git push échoue et le script s'arrête.
if [[ "$DRY_RUN" != "1" ]]; then
  git push origin "$TAG"
fi

OS=linux
ARCH=amd64
BIN="bin/ticketing-${OS}-${ARCH}"
STAGE="dist/${TAG}/ticketing-${TAG}-${OS}-${ARCH}"
ARCHIVE="dist/ticketing-${TAG}-${OS}-${ARCH}.tar.gz"

rm -rf "dist/${TAG}" "$ARCHIVE" "$ARCHIVE.sha256"
mkdir -p "$STAGE/web" "$STAGE/data"

echo "compilation de $BIN..."
CGO_ENABLED=0 GOOS="$OS" GOARCH="$ARCH" go build -trimpath -ldflags "-s -w" -o "$BIN" .

cp -p "$BIN" "$STAGE/ticketing"
cp -p config.yaml "$STAGE/config.yaml"
cp -p README.md "$STAGE/README.md"
cp -R web/templates "$STAGE/web/templates"
cp -R web/static "$STAGE/web/static"

tar -czf "$ARCHIVE" -C "dist/${TAG}" "ticketing-${TAG}-${OS}-${ARCH}"
( cd dist && sha256sum "$(basename "$ARCHIVE")" > "$(basename "$ARCHIVE").sha256" )

LIST="$(mktemp)"
trap 'rm -f "$LIST"' EXIT
tar -tzf "$ARCHIVE" > "$LIST"
for entry in \
  "ticketing-${TAG}-${OS}-${ARCH}/ticketing" \
  "ticketing-${TAG}-${OS}-${ARCH}/config.yaml" \
  "ticketing-${TAG}-${OS}-${ARCH}/web/templates/partials.html" \
  "ticketing-${TAG}-${OS}-${ARCH}/web/static/vendor/tailwind.css" \
  "ticketing-${TAG}-${OS}-${ARCH}/data/"
do
  if ! grep -qx "$entry" "$LIST"; then
    echo "archive incomplète: $entry manquant" >&2
    exit 1
  fi
done

if [[ "$DRY_RUN" == "1" ]]; then
  echo "DRY_RUN=1: release non publiée."
  echo "archive prête: $ARCHIVE"
  echo "checksum:     $ARCHIVE.sha256"
  exit 0
fi

echo "publication de la release $TAG..."
gh release create "$TAG" \
  --title "$TAG" \
  --generate-notes \
  "$ARCHIVE" "$ARCHIVE.sha256"

echo "release $TAG publiée:"
gh release view "$TAG" --json url,assets --jq '.url, (.assets[] | "\(.name) (\(.size) octets)")'
