$ErrorActionPreference = "Stop"

# Set environment variables for AWS Lambda (AL2023)
$env:GOOS = "linux"
$env:GOARCH = "arm64" # building for ARM64 (Graviton2/3). Change to amd64 if needed.
$env:CGO_ENABLED = "0"

Write-Host "Building bootstrap binary for provided.al2023 (linux/arm64)..."
go build -tags lambda.norpc -o bootstrap main.go

if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed!" -ForegroundColor Red
    exit 1
}

Write-Host "Zipping bootstrap binary to function.zip using Go tool (preserves +x permissions)..."
go run tools/zip.go bootstrap function.zip

Write-Host "Build complete! Artifact: function.zip" -ForegroundColor Green
