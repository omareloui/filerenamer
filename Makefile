.PHONY: build run clean test install

BINARY=filerenamer

build:
	go build -o build/$(BINARY) .

run: build
	./build/$(BINARY) $(ARGS)

install:
	go install .

test:
	go test ./...

clean:
	rm -f build/$(BINARY)
	rm -f /tmp/filerenamer_thumb.png
