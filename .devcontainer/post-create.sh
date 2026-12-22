#!/usr/bin/env bash
set -euo pipefail

go mod download

# Tools used by the Makefile / Dockerfile
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
go install mvdan.cc/gofumpt@latest
go install github.com/caddyserver/xcaddy/cmd/xcaddy@latest
