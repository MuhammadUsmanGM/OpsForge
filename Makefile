BINARY    := devtool
VERSION   := 1.0.0
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS   := -ldflags "-X github.com/MuhammadUsmanGM/OpsForge/internal/commands.Version=$(VERSION) -X github.com/MuhammadUsmanGM/OpsForge/internal/commands.BuildTime=$(BUILD_TIME)"

.PHONY: build test vet clean

build:
	go build $(LDFLAGS) -o $(BINARY) .

test:
	go test ./... -v

vet:
	go vet ./...

clean:
	rm -f $(BINARY) $(BINARY).exe
