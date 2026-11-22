GO        ?= go
GOBIN     := $(shell $(GO) env GOBIN)
GOBIN     := $(if $(GOBIN),$(GOBIN),$(shell $(GO) env GOPATH)/bin)
GREMLINS  ?= $(shell command -v gremlins 2>/dev/null || echo $(GOBIN)/gremlins)
ARCHLINT  ?= $(shell command -v go-arch-lint 2>/dev/null || echo $(GOBIN)/go-arch-lint)
TAILWIND  ?= tailwindcss
GREMLINS_VERSION ?= latest
TAG       ?= $(shell git describe --tags --exact-match 2>/dev/null)

.PHONY: run build release fmt vet test coverage mutation check-arch ci tools tailwind tidy

## run: démarre l'application (base SQLite par défaut)
run:
	$(GO) run .

## build: compile le binaire dans bin/ticketing
build:
	$(GO) build -o bin/ticketing .

## release: construit et publie une release GitHub à partir du tag git courant
release:
	@if [ -z "$(TAG)" ]; then \
		echo "Aucun tag exact sur HEAD. Créez un tag, ex. : git tag -a v0.1.1 -m 'v0.1.1'"; \
		exit 1; \
	fi
	./scripts/release.sh "$(TAG)"

## fmt: formate le code Go
fmt:
	$(GO) fmt ./...

## vet: analyse statique
vet:
	$(GO) vet ./...

## tidy: synchronise go.mod / go.sum
tidy:
	$(GO) mod tidy

## test: lance les tests avec couverture et échoue si < 100%
## (le package `main` est exclu : c'est un unique appel os.Exit, voir TESTING.md)
test:
	$(GO) test ./... -covermode=atomic -coverprofile=coverage.out
	./scripts/check-coverage.sh coverage.out

## coverage: alias de test
coverage: test

## mutation: lance Gremlins (100% efficacy et mutant-coverage exigés)
mutation:
	$(GREMLINS) unleash --config=.gremlins.yaml --threshold-efficacy 100 --threshold-mcover 100

## check-arch: vérifie le sens des dépendances (go-arch-lint)
check-arch:
	$(ARCHLINT) check

## ci: tests + mutation testing + architecture (pipeline complet)
ci: test mutation check-arch

## tools: installe les outils de développement (gremlins, go-arch-lint)
tools:
	$(GO) install github.com/go-gremlins/gremlins/cmd/gremlins@$(GREMLINS_VERSION)
	$(GO) install github.com/fe3dback/go-arch-lint@latest

## tailwind: régénère le CSS Tailwind vendoré
tailwind:
	$(TAILWIND) -c tailwind.config.js -i web/tailwind.input.css -o web/static/vendor/tailwind.css --minify
