# Makefile for File Encryption CLI
BINARY_NAME=main
GO_FILES=main.go
SAMPLE_KEY=bHB&fuw2GD*I@B

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@go build -o $(BINARY_NAME) $(GO_FILES)
	@echo "Build complete: $(BINARY_NAME)"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -f $(BINARY_NAME)
	@rm -f *.txt
	@rm -f test-*
	@echo "Clean complete"

# Create a test file for demonstration with JSON format similar to the real data
create-test-file:
	@echo "Creating test file with JSON records..."
	@echo '{"_id": "TEST001", "name": "John Doe", "card": {"type": "CREDIT", "serial": "4000000000000001", "provider": "VISA 16 digit", "code": "123"}, "meta": {"seed_location": ["40.7128", "-74.0060"], "private_host": "test-host.example.com", "registar_id": "1001", "ipv4": "192.168.1.1"}, "trackers": ["978-1-23456-789-0"], "resource_id": "test:resource:001", "private_resource_id": "aa:bb:cc:dd:ee:ff", "bsn_id": "978-1-00000-001-1", "bit_hash": "test_hash_001", "pass_key": "test_pass_key_001", "digest": "test_digest_001"}' > test-data.txt
	@echo '{"_id": "TEST002", "name": "Jane Smith", "card": {"type": "CREDIT", "serial": "4000000000000002", "provider": "VISA 16 digit", "code": "456"}, "meta": {"seed_location": ["34.0522", "-118.2437"], "private_host": "test-host2.example.com", "registar_id": "1002", "ipv4": "192.168.1.2"}, "trackers": ["978-1-23456-790-6"], "resource_id": "test:resource:002", "private_resource_id": "ff:ee:dd:cc:bb:aa", "bsn_id": "978-1-00000-002-8", "bit_hash": "test_hash_002", "pass_key": "test_pass_key_002", "digest": "test_digest_002"}' >> test-data.txt
	@echo '{"_id": "TEST003", "name": "Bob Johnson", "card": {"type": "CREDIT", "serial": "5500000000000004", "provider": "MASTERCARD", "code": "789"}, "meta": {"seed_location": ["41.8781", "-87.6298"], "private_host": "test-host3.example.com", "registar_id": "1003", "ipv4": "192.168.1.3"}, "trackers": ["978-1-23456-791-3"], "resource_id": "test:resource:003", "private_resource_id": "11:22:33:44:55:66", "bsn_id": "978-1-00000-003-5", "bit_hash": "test_hash_003", "pass_key": "test_pass_key_003", "digest": "test_digest_003"}' >> test-data.txt
	@echo "Test file created with JSON format: test-data.txt"

# Encrypt the test file
test-encrypt: build create-test-file
	@echo "Encrypting test file..."
	@./$(BINARY_NAME) encrypt --file test-data.txt --key "$(SAMPLE_KEY)" --out test-data-enc.txt
	@echo "Encryption complete: test-data-enc.txt"

# Decrypt the test file
test-decrypt: test-encrypt
	@echo "Decrypting test file..."
	@./$(BINARY_NAME) decrypt --file test-data-enc.txt --key "$(SAMPLE_KEY)" --out test-data-dec.txt
	@echo "Decryption complete: test-data-dec.txt"

# Verify the encryption/decryption process
test-verify: test-decrypt
	@echo "Verifying encryption/decryption process..."
	@if diff -q test-data.txt test-data-dec.txt > /dev/null; then \
		echo "✅ SUCCESS: Original and decrypted files match!"; \
	else \
		echo "❌ FAILURE: Files do not match!"; \
		echo "Showing differences:"; \
		diff test-data.txt test-data-dec.txt; \
	fi

# Run full test suite
test: test-verify
	@echo "All tests completed"

# Show file sizes and contents for demonstration
demo: test
	@echo "\n=== DEMONSTRATION ==="
	@echo "Original file size:"
	@ls -lh test-data.txt
	@echo "\nEncrypted file size:"
	@ls -lh test-data-enc.txt
	@echo "\nDecrypted file size:"
	@ls -lh test-data-dec.txt
	@echo "\n=== Original Content ==="
	@cat test-data.txt
	@echo "\n=== Encrypted Content (first 200 chars) ==="
	@head -c 200 test-data-enc.txt
	@echo "\n..."
	@echo "\n=== Decrypted Content ==="
	@cat test-data-dec.txt

# Install dependencies
deps:
	@echo "Installing Go dependencies..."
	@go mod init file-encryption 2>/dev/null || true
	@go mod tidy

# Run with actual large file (if available)
encrypt-large:
	@if [ -f "imp-data.txt" ]; then \
		echo "Encrypting large file..."; \
		./$(BINARY_NAME) encrypt --file imp-data.txt --key "$(SAMPLE_KEY)" --out imp-data-enc.txt; \
	else \
		echo "Large file 'imp-data.txt' not found. Use 'make test' for demonstration."; \
	fi

decrypt-large:
	@if [ -f "imp-data-enc.txt" ]; then \
		echo "Decrypting large file..."; \
		./$(BINARY_NAME) decrypt --file imp-data-enc.txt --key "$(SAMPLE_KEY)" --out imp-data-dec.txt; \
	else \
		echo "Encrypted file 'imp-data-enc.txt' not found. Run 'make encrypt-large' first."; \
	fi

# Help
help:
	@echo "Available commands:"
	@echo "  make build          - Build the binary"
	@echo "  make test           - Run full test suite with verification"
	@echo "  make demo           - Run demo with file size comparison"
	@echo "  make test-encrypt   - Test encryption only"
	@echo "  make test-decrypt   - Test decryption only"
	@echo "  make encrypt-large  - Encrypt the actual large file (if available)"
	@echo "  make decrypt-large  - Decrypt the actual large file"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make deps           - Install Go dependencies"
	@echo "  make help           - Show this help"
	@echo ""
	@echo "Example usage:"
	@echo "  make demo           # Full demonstration"
	@echo "  make build          # Just build the binary"

.PHONY: build clean test test-encrypt test-decrypt test-verify demo deps encrypt-large decrypt-large create-test-file help

.DEFAULT_GOAL := help
