# Authorize Service

This project is an AWS Lambda Authorizer service written in Go. It is designed to run on the `provided.al2023` runtime.

## Overview

The service acts as a middleware authorizer for API Gateway (or similar endpoints).
Currently, it is configured to return a 200 OK equivalent (an **Allow** IAM Policy) for any requested resource, effectively acting as a pass-through authorizer.

## Prerequisites

- Go 1.20+ (1.23 recommended)
- Git (for version control)

## Building the Project

The build process produces a `function.zip` artifact containing the Lambda binary (`bootstrap`), ready for deployment to AWS Lambda using the `provided.al2023` runtime.

### Windows (PowerShell)

Run the provided PowerShell script:

```powershell
.\build.ps1
```

This will:
1. Compile the Go code for Linux/ARM64 (default for AL2023 Graviton).
2. Create a `function.zip` utilizing a custom Go tool to ensure correct file permissions inside the zip.

### Linux / macOS

Run the shell script:

```bash
chmod +x build.sh
./build.sh
```

### Manual Build

If you prefer to build manually:

```bash
# Set environment for linux build
export GOOS=linux
export GOARCH=arm64 # Or amd64
export CGO_ENABLED=0

# Build binary named 'bootstrap'
go build -tags lambda.norpc -o bootstrap main.go

# Zip it (ensure it has executable permissions)
zip -j function.zip bootstrap
```

## Deployment

1. Create an AWS Lambda function with runtime `provided.al2023`.
2. Architecture: `arm64` (if using default build scripts) or `x86_64` (if changed).
3. Upload `function.zip`.
4. Configure handler: `bootstrap` (though for provided runtime, handler name is less strict, convention is `bootstrap`).

## Architecture Note

The build scripts default to `GOARCH=arm64` which targets AWS Graviton2/3 processors (better price/performance). If your existing Lambda is `x86_64`, update the scripts to use `GOARCH=amd64`.

```bash

## build

```bash
GOOS=linux GOARCH=amd64 go build -o ../infra-terraform/builds/auth/bootstrap ./cmd/create-preference/main.go && zip -j ../infra-terraform/builds/auth/auth.zip ../infra-terraform/builds/auth/bootstrap
```
```