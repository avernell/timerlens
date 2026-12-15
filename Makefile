.PHONY: test vet build
test:
	go test ./...
vet:
	go vet ./...
build:
	go build -trimpath -o timerlens ./cmd/timerlens
