BINARY   := claude-tokens
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS  := -s -w -X main.version=$(VERSION)
GOLANGCI := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

PREFIX      ?= $(HOME)/.local/bin
LABEL       := io.github.filimonovadm.claude-tokens
AGENT_PLIST := $(HOME)/Library/LaunchAgents/$(LABEL).plist

.PHONY: build universal test lint install uninstall clean

# Build to a temp file and rename: overwriting a running binary in place makes
# macOS kill the next launch with a code-signing error (cached signature per inode).
build: ## Build for the current architecture
	go build -trimpath -ldflags '$(LDFLAGS)' -o $(BINARY).tmp .
	mv -f $(BINARY).tmp $(BINARY)

universal: ## Build a universal (arm64 + x86_64) binary into dist/
	mkdir -p dist
	CGO_ENABLED=1 GOARCH=arm64 go build -trimpath -ldflags '$(LDFLAGS)' -o dist/$(BINARY)-arm64 .
	CGO_ENABLED=1 GOARCH=amd64 go build -trimpath -ldflags '$(LDFLAGS)' -o dist/$(BINARY)-amd64 .
	lipo -create -output dist/$(BINARY) dist/$(BINARY)-arm64 dist/$(BINARY)-amd64
	rm dist/$(BINARY)-arm64 dist/$(BINARY)-amd64

test: ## Run tests with the race detector
	go test -race ./...

lint: ## Run golangci-lint
	go run $(GOLANGCI) run ./...

install: build ## Install the binary and start it at login via launchd
	install -d $(PREFIX) $(dir $(AGENT_PLIST))
	install -m 0755 $(BINARY) $(PREFIX)/$(BINARY)
	sed -e 's|@LABEL@|$(LABEL)|' -e 's|@BINARY@|$(PREFIX)/$(BINARY)|' packaging/launchagent.plist > $(AGENT_PLIST)
	-launchctl bootout gui/$$(id -u) $(AGENT_PLIST) 2>/dev/null
	launchctl bootstrap gui/$$(id -u) $(AGENT_PLIST)

uninstall: ## Stop the agent and remove installed files
	-launchctl bootout gui/$$(id -u) $(AGENT_PLIST) 2>/dev/null
	rm -f $(AGENT_PLIST) $(PREFIX)/$(BINARY)

clean:
	rm -rf $(BINARY) dist
