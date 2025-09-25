# File Encryption CLI

A high-performance, multi-threaded file encryption/decryption tool written in Go. This CLI tool is designed to handle large files efficiently using AES-GCM encryption with concurrent processing.

## Features

- **AES-GCM Encryption**: Industry-standard encryption with authentication
- **Multi-threaded Processing**: Utilizes all CPU cores for maximum performance
- **Large File Support**: Optimized for processing files of any size
- **Hex Encoding**: Encrypted output is hex-encoded for safe storage
- **Progress Tracking**: Real-time progress updates and performance metrics
- **Error Handling**: Robust error handling with detailed logging

## Installation

### Prerequisites
- Go 1.19 or later
- Make (optional, for using the Makefile)

### Setup
1. Clone or download this repository
2. Navigate to the project directory
3. Install dependencies:
   ```bash
   make deps
   ```

## Usage

### Basic Commands

#### Encrypt a file
```bash
go run main.go encrypt --file ./input.txt --key 'your-encryption-key' --out ./encrypted.txt
```

#### Decrypt a file
```bash
go run main.go decrypt --file ./encrypted.txt --key 'your-encryption-key' --out ./decrypted.txt
```

### Important: Handling Special Characters in Keys

If your encryption key contains special characters (like `&`, `*`, `!`, etc.), you must quote the key parameter:

```bash
# ✅ Correct - with single quotes
go run main.go encrypt --file ./data.txt --key 'bHB&fuw2GD*I@B' --out ./encrypted.txt

# ✅ Correct - with double quotes
go run main.go encrypt --file ./data.txt --key "bHB&fuw2GD*I@B" --out ./encrypted.txt

# ❌ Wrong - shell will interpret special characters
go run main.go encrypt --file ./data.txt --key bHB&fuw2GD*I@B --out ./encrypted.txt
```

### Command Line Arguments

| Flag | Description | Required |
|------|-------------|----------|
| `--file` | Path to the input file | Yes |
| `--key` | Encryption/decryption key | Yes |
| `--out` | Path to the output file | Yes |

## Using the Makefile

The project includes a convenient Makefile with predefined commands:

### Build the binary
```bash
make build
```

### Run tests with sample data
```bash
make test
```

### Run full demonstration
```bash
make demo
```

### Encrypt large files (if available)
```bash
make encrypt-large
```

### Decrypt large files
```bash
make decrypt-large
```

### Clean build artifacts
```bash
make clean
```

### Show help
```bash
make help
```

## How It Works

### Encryption Process
1. **Key Hashing**: The provided key is hashed using MD5 with additional entropy for AES-256 compatibility
2. **File Reading**: Input file is read line by line with optimized buffering
3. **Concurrent Processing**: Each line is processed by a separate worker goroutine
4. **AES-GCM Encryption**: Each line is encrypted using AES-GCM with a unique nonce
5. **Hex Encoding**: Encrypted data is hex-encoded for safe storage
6. **Output**: Results are written to the output file in the original order

### Decryption Process
1. **Key Hashing**: Same key hashing process as encryption
2. **Hex Decoding**: Encrypted file is read and hex-decoded line by line
3. **Concurrent Processing**: Each encrypted line is processed by a separate worker goroutine
4. **AES-GCM Decryption**: Each line is decrypted using AES-GCM
5. **Output**: Decrypted data is written to the output file

### Performance Features
- **Multi-threading**: Uses all available CPU cores (`runtime.NumCPU()`)
- **Optimized Buffering**: 64KB buffer size for efficient I/O
- **Progress Tracking**: Updates every 10,000 processed lines
- **Performance Metrics**: Detailed statistics including processing speed

## Security Features

- **AES-256-GCM**: Military-grade encryption with authentication
- **Unique Nonces**: Each encryption operation uses a cryptographically secure random nonce
- **Key Derivation**: Enhanced key hashing with multiple rounds for additional entropy
- **Authentication**: GCM mode provides built-in authentication to prevent tampering

## Performance

The tool is optimized for large files and provides detailed performance metrics:

```
Processing completed in 2.3s
Lines processed: 1,000,000
Bytes read: 156,789,123 (149.5 MB)
Bytes written: 209,456,789 (199.7 MB)
Workers used: 8
Processing speed: 65.0 MB/s
```

## Example Output

### Encrypted File Format
The encrypted file contains hex-encoded strings, one per line:
```
a1b2c3d4e5f6789012345678901234567890abcdef1234567890abcdef1234567890abcdef
f1e2d3c4b5a6978012345678901234567890abcdef1234567890abcdef1234567890abcdef
...
```

### Performance Log
```
2024/01/15 10:30:15 main.go:168: Starting encryption operation
2024/01/15 10:30:15 main.go:169: Input file: ./imp-data.txt
2024/01/15 10:30:15 main.go:170: Output file: ./imp-data-enc.txt
2024/01/15 10:30:15 main.go:171: Using 8 worker goroutines
2024/01/15 10:30:15 main.go:172: Processing JSON records with sensitive data - ensuring secure encryption
2024/01/15 10:30:15 main.go:176: Encryption key hash: a1b2c3d4e5f67890...
2024/01/15 10:30:17 main.go:248: Read 10000 lines so far...
...
```

## File Structure

```
file-encryption-cli/
├── main.go          # Main application code
├── go.mod           # Go module file
├── Makefile         # Build and test automation
├── README.md        # This file
├── .gitignore       # Git ignore rules
├── imp-data.txt     # Large input file (ignored by git)
└── imp-data-enc.txt # Encrypted output file (ignored by git)
```

## Error Handling

The tool provides comprehensive error handling:
- File existence validation
- Permission checking
- Encryption/decryption error handling
- Detailed error messages with context

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

This project is open source. Please check the license file for details.

## Troubleshooting

### Common Issues

**Shell interprets special characters in key:**
- Solution: Always quote your key parameter: `--key 'your-key-here'`

**File not found errors:**
- Ensure the input file exists and you have read permissions
- Use absolute paths if relative paths don't work

**Permission denied:**
- Ensure you have write permissions for the output directory
- Check if the output file already exists and is writable

**Out of memory errors:**
- The tool processes files line by line, so it should handle very large files
- If you encounter memory issues, check available system memory

### Getting Help

Run the tool without arguments to see usage information:
```bash
go run main.go
```

This will display detailed usage instructions and examples.
