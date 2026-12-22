.PHONY: build web demo check

build: web
	go build -o bin/dgs-market ./cmd/dgs-market

web:
	cd web && npm ci && npm run build

# Serve the invented data in examples/demo.
demo: build
	bin/dgs-market -config examples/demo/config.yaml

# Every check that must pass before a commit.
check:
	go vet ./...
	test -z "$$(gofmt -l cmd internal web/embed.go)"
	go mod tidy -diff
	go test -race ./...
	cd web && npm run check
