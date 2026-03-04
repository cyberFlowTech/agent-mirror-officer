APP := history-mirror-officer
CMD := ./cmd/history-mirror-officer

.PHONY: setup run test vet lint fmt tidy check

setup:
	go mod download

run:
	go run $(CMD)

test:
	go test ./...

vet:
	go vet ./...

lint: vet

fmt:
	go fmt ./...

tidy:
	go mod tidy

check: test vet

