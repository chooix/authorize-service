#!/bin/bash
set -e

# Build for provided.al2023 (Linux on ARM64)
# Change to GOARCH=amd64 if running on Intel/AMD architecture
export GOOS=linux
export GOARCH=arm64
export CGO_ENABLED=0

echo "Building bootstrap binary..."
go build -tags lambda.norpc -o bootstrap main.go

echo "Zipping bootstrap binary to function.zip using Go tool..."
go run tools/zip.go bootstrap function.zip

echo "Build complete! Artifact: function.zip"
