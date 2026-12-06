APP      := voidstrike
BIN      := bin/$(APP)
WASM     := web/game.wasm
GO       ?= go
GOROOT   := $(shell $(GO) env GOROOT)
WASM_EXEC := $(GOROOT)/lib/wasm/wasm_exec.js
ifeq (,$(wildcard $(WASM_EXEC)))
WASM_EXEC := $(GOROOT)/misc/wasm/wasm_exec.js
endif

# Packages that have no cgo/display dependency and run anywhere.
LOGIC_PKGS := ./internal/core/... ./internal/storage/... ./tests/...

.PHONY: help build run test test-all bench fmt fmt-check vet wasm serve clean ci docker-check

help:
	@echo "VoidStrike targets:"
	@echo "  make run       run natively (requires X11/GL dev libraries)"
	@echo "  make wasm      build web/game.wasm + wasm_exec.js"
	@echo "  make serve     build wasm and serve http://localhost:8080"
	@echo "  make test      run display-independent unit/integration tests"
	@echo "  make vet       vet display-independent packages"
	@echo "  make bench     run simulation benchmarks"
	@echo "  make ci        fmt-check + vet + test + wasm"

build:
	$(GO) build -trimpath -o $(BIN) ./cmd/game

run:
	$(GO) run ./cmd/game

test:
	$(GO) test $(LOGIC_PKGS)

test-all:
	$(GO) test ./...

bench:
	$(GO) test -bench=. -benchmem ./internal/core/

fmt:
	gofmt -w .

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed on:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet $(LOGIC_PKGS)

wasm:
	mkdir -p web
	GOOS=js GOARCH=wasm $(GO) build -trimpath -ldflags="-s -w" -o $(WASM) ./cmd/game
	cp "$(WASM_EXEC)" web/wasm_exec.js
	@echo "wasm build: $$(du -h $(WASM) | cut -f1)"

serve: wasm
	@echo "Serving on http://localhost:8080"
	python3 -m http.server 8080 --directory web

clean:
	rm -f $(BIN) $(WASM) web/wasm_exec.js

ci: fmt-check vet test wasm
