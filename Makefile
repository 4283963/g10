.PHONY: all build clean test lint

BINARY_NAME := binaryguard
BUILD_DIR := build

all: build

build: build-extractor build-analyzer build-renderer
	@echo "=== Build complete ==="

build-extractor:
	@echo "=== Building binary-extractor (Rust) ==="
	@cd binary-extractor && cargo build --release
	@mkdir -p $(BUILD_DIR)
	@cp binary-extractor/target/release/binary-extractor $(BUILD_DIR)/

build-analyzer:
	@echo "=== Building dependency-analyzer (Go) ==="
	@cd dependency-analyzer && go build -o ../$(BUILD_DIR)/$(BINARY_NAME) ./cmd/binaryguard

build-renderer:
	@echo "=== Installing report-renderer (Python) ==="
	@cd report-renderer && pip install -e . -q

test: test-extractor test-analyzer test-renderer
	@echo "=== All tests passed ==="

test-extractor:
	@cd binary-extractor && cargo test

test-analyzer:
	@cd dependency-analyzer && go test ./...

test-renderer:
	@cd report-renderer && python -m pytest tests/ -v

lint:
	@cd binary-extractor && cargo clippy -- -D warnings
	@cd dependency-analyzer && go vet ./...
	@cd report-renderer && python -m flake8 binaryguard_renderer/

clean:
	@rm -rf $(BUILD_DIR)
	@cd binary-extractor && cargo clean
	@cd dependency-analyzer && go clean
	@echo "=== Clean complete ==="
