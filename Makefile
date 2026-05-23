.PHONY: build run test clean

build:
	go build -o maxplus-relay.exe ./cmd/maxplus-relay

run: build
	./maxplus-relay.exe -config config.example.yaml

test:
	go test ./...

clean:
	rm -f maxplus-relay.exe
