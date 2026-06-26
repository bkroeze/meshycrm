set dotenv-load := false

default:
    just --list

fmt:
    gofmt -w cmd internal tests

test PACKAGE="./...":
    go test {{PACKAGE}}

e2e:
    go test ./tests/e2e

lint:
    go vet ./...

verify: fmt test lint

run *ARGS:
    go run ./cmd/meshycrm {{ARGS}}

tui:
    go run ./cmd/meshycrm tui

tidy:
    go mod tidy
