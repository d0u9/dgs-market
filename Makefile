.PHONY: build demo check

build:
	go build -o bin/dgs-market ./cmd/dgs-market

# Serve the invented data in examples/demo.
demo: build
	bin/dgs-market -config examples/demo/config.yaml

# Every check that must pass before a commit.
check:
	go vet ./...
	test -z "$$(gofmt -l cmd internal)"
	go mod tidy -diff
	go test -race ./...
	cd web && npm run check
