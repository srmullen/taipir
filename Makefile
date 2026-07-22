.PHONY: web build

# Builds the Svelte UI into web/dist, which pkg/server embeds via go:embed.
# Required before `go build`/`go vet`/`go test` — see docs/adr/0009.
web:
	npm --prefix web ci
	npm --prefix web run build

build: web
	go build -o bin/taipir .
