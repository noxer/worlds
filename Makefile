WEB_OUT ?= build/web
# Extra flags for the browser build (the Pages workflow strips symbols).
WEB_FLAGS ?=
# staticcheck, pinned so CI and local runs agree.
STATICCHECK ?= honnef.co/go/tools/cmd/staticcheck@2026.2.2

.PHONY: run test web serve fmt-check lint race check maps check-maps balance

run:
	go run ./cmd/worlds

test:
	go vet ./...
	go test ./...

# Formatting: lists any file gofmt would change, and fails if there is one.
fmt-check:
	@out="$$(gofmt -l $$(git ls-files '*.go'))"; if [ -n "$$out" ]; then echo "gofmt would change:"; echo "$$out"; exit 1; fi

# Built with the module's Go version (go run pkg@version would otherwise
# use whatever go is installed, which may be older than go.mod's).
lint:
	GOTOOLCHAIN=$$(go env GOVERSION) go run $(STATICCHECK) ./...

# The race detector on the packages with concurrency (chunk streaming).
race:
	go test -race ./internal/world/ ./internal/gen/ ./internal/infra/

# Everything CI checks (.github/workflows/ci.yml), in the same order.
check: fmt-check check-maps
	go vet ./...
	$(MAKE) lint
	go test ./...
	$(MAKE) race
	go build ./cmd/worlds
	$(MAKE) web WEB_FLAGS='-trimpath -ldflags=-s\ -w'

# The balance simulation (internal/scene/balance_test.go): plays the fights of
# a part of the story many times with the AI on both sides, at the levels
# and gear the party should have by then, and prints how they go.
# BALANCE: 1 (the Greyfell Deep), archive, gullet, kelmouth, or why (also
# lists who is left standing in a fight that never ends); BALANCE_MAP: one
# map only.
BALANCE ?= 1
BALANCE_MAP ?=
balance:
	BALANCE=$(BALANCE) BALANCE_MAP=$(BALANCE_MAP) go test -count=1 -run TestBalance -v ./internal/scene/ | grep -v '^[=-]'

# Browser build: build/web contains everything a static web server needs.
web:
	mkdir -p $(WEB_OUT)
	GOOS=js GOARCH=wasm go build $(WEB_FLAGS) -o $(WEB_OUT)/worlds.wasm ./cmd/worlds
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $(WEB_OUT)/
	cp web/*.png web/manifest.webmanifest $(WEB_OUT)/
	v=$$(cat $(WEB_OUT)/worlds.wasm $(WEB_OUT)/wasm_exec.js web/* | sha256sum | cut -c1-12); \
	size=$$(wc -c < $(WEB_OUT)/worlds.wasm | tr -d ' '); \
	for f in index.html sw.js; do sed -e "s/@VERSION@/$$v/g" -e "s/@SIZE@/$$size/g" web/$$f > $(WEB_OUT)/$$f; done

serve: web
	python3 -m http.server --directory $(WEB_OUT) 8080

# Regenerate the generated maps, prefabs and tile sheets (tools/art/regen.py;
# the sheets need Pillow: pip install -r tools/art/requirements.txt).
maps:
	python3 tools/art/regen.py

# Check that the committed maps and sheets are what the generators make.
check-maps:
	python3 tools/art/regen.py --check
