GO        ?= go
GOBIN     := $(shell $(GO) env GOBIN)
GOBIN     := $(if $(GOBIN),$(GOBIN),$(shell $(GO) env GOPATH)/bin)
GREMLINS  ?= $(shell command -v gremlins 2>/dev/null || echo $(GOBIN)/gremlins)
TAILWIND  ?= tailwindcss
GREMLINS_VERSION ?= latest

.PHONY: run build fmt vet test coverage mutation ci tools tailwind tidy

## run: démarre l'application (base SQLite par défaut)
run:
	$(GO) run .

## build: compile le binaire dans bin/ticketing
build:
	$(GO) build -o bin/ticketing .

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
	$(GO) test ./internal/... -covermode=atomic -coverprofile=coverage.out
	./scripts/check-coverage.sh coverage.out

## coverage: alias de test
coverage: test

## mutation: lance Gremlins (100% efficacy et mutant-coverage exigés)
mutation:
	$(GREMLINS) unleash --config=.gremlins.yaml --threshold-efficacy 100 --threshold-mcover 100

## ci: tests + mutation testing (pipeline complet)
ci: test mutation

## tools: installe les outils de développement (gremlins)
tools:
	$(GO) install github.com/go-gremlins/gremlins/cmd/gremlins@$(GREMLINS_VERSION)

## tailwind: régénère le CSS Tailwind vendoré
tailwind:
	$(TAILWIND) -c tailwind.config.js -i web/tailwind.input.css -o web/static/vendor/tailwind.css --minify
