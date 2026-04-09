BINARY := bg2md
PKG    := ./cmd/bg2md

.PHONY: build run tidy cross clean

build:
	go build -o $(BINARY) $(PKG)

run: build
	./$(BINARY) $(ARGS)

tidy:
	go mod tidy

# Cross-compile to common targets. Output goes to dist/.
cross:
	mkdir -p dist
	GOOS=darwin  GOARCH=arm64 go build -o dist/$(BINARY)-darwin-arm64  $(PKG)
	GOOS=darwin  GOARCH=amd64 go build -o dist/$(BINARY)-darwin-amd64  $(PKG)
	GOOS=linux   GOARCH=amd64 go build -o dist/$(BINARY)-linux-amd64   $(PKG)
	GOOS=linux   GOARCH=arm64 go build -o dist/$(BINARY)-linux-arm64   $(PKG)
	GOOS=windows GOARCH=amd64 go build -o dist/$(BINARY)-windows-amd64.exe $(PKG)

clean:
	rm -rf $(BINARY) dist
