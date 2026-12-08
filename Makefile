.PHONY: vet test test-race generate dev shots

vet:
	go vet ./... && go tool mygo vet . && go run ./cmd/daylint ./...

test:
	go test -v ./...

test-race:
	go test -race -count=1 ./...

generate:
	go tool mygo generate

dev:
	go tool mygo dev

shots:
	go run ./devtools/shots -out /tmp/dayline-shots
