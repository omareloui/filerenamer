.PHONY: build run clean test install

BINARY=filerenamer

build:
	go build -o $(BINARY) .

run: build
	./$(BINARY) $(ARGS)

install:
	go install .

test:
	go test ./...

clean:
	rm -f $(BINARY)
	rm -f /tmp/filerenamer_thumb.png
