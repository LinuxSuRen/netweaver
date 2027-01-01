.PHONY: test run

test:
	go test ./...

run:
	go run ./cmd/netweaver -config configs/example.yaml
