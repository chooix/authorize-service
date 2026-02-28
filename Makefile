

build:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o ../infra-terraform/builds/auth/bootstrap ./main.go
