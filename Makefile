WEB_OUT ?= build/web
# Extra flags for the browser build (the Pages workflow strips symbols).
WEB_FLAGS ?=

.PHONY: run test web serve maps check-maps

run:
	go run ./cmd/worlds

test:
	go vet ./...
	go test ./...

# Browser build: build/web contains everything a static web server needs.
web:
	mkdir -p $(WEB_OUT)
	GOOS=js GOARCH=wasm go build $(WEB_FLAGS) -o $(WEB_OUT)/worlds.wasm ./cmd/worlds
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $(WEB_OUT)/
	cp web/index.html $(WEB_OUT)/

serve: web
	python3 -m http.server --directory $(WEB_OUT) 8080

# Regenerate the generated maps, prefabs and tile sheets (tools/art/regen.py;
# the sheets need Pillow: pip install -r tools/art/requirements.txt).
maps:
	python3 tools/art/regen.py

# Check that the committed maps and sheets are what the generators make.
check-maps:
	python3 tools/art/regen.py --check
