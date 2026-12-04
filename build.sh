#!/bin/sh
set -e

echo "[Sidecar7] Tidying module & running go vet..."
go mod tidy
go vet code.go

echo "[Sidecar7] Building standalone binary..."
go build -ldflags="-s -w" -o sidecar7 code.go

mkdir -p avatars
echo "[Sidecar7] Done -> ./sidecar7"
