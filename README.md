# PDF Processor (CPU)

Parallel PDF to cropped Markdown converter for CPU-only systems.

[![Go](https://img.shields.io/badge/Go-1.22+-blue)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

## Overview

This is the CPU-only version of pdf-processor. For GPU-accelerated versions:

- **[CUDA Version](https://github.com/rjotelu/pdf-processor-cuda)** - NVIDIA GPU support
- **[ROCm Version](https://github.com/rjotelu/pdf-processor-rocm)** - AMD GPU support

## Downloads

| OS | Architecture | Binary |
|----|--------------|--------|
| Linux | x86_64 | `bin/pdf-processor` |

## Build

### Prerequisites

```bash
# Install dependencies
sudo apt-get install poppler-utils tesseract-ocr golang-go

# Build
go build -o bin/pdf-processor ./cmd/
```

### Build Options

```bash
# Optimized build
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/pdf-processor ./cmd/

# With debug symbols
go build -o bin/pdf-processor ./cmd/
```

## Usage

```bash
./bin/pdf-processor -dir /path/to/pdfs -workers 8 -dpi 300 -lang eng
```

### Command Line Options

```
  -dir string        Directory to scan for PDF files (default: ".")
  -pdf-workers int   Number of PDFs to process concurrently (default: 2)
  -workers int       Number of parallel crop/ocr workers (default: CPU cores)
  -dpi int           PDF render DPI (default: 300)
  -x1 int            Crop box X1 (default: 154)
  -y1 int            Crop box Y1 (default: 236)
  -x2 int            Crop box X2 (default: 2392)
  -y2 int            Crop box Y2 (default: 3007)
  -lang string       Tesseract OCR language (default: "eng")
  -v                 Enable verbose logging
```

## Examples

```bash
# Process all PDFs in current directory
./bin/pdf-processor

# Process specific directory with 16 workers
./bin/pdf-processor -dir ~/Documents/PDFs -workers 16

# High DPI rendering (600 DPI)
./bin/pdf-processor -dpi 600 -workers 4

# Indonesian language OCR
./bin/pdf-processor -lang ind

# Verbose output
./bin/pdf-processor -v -dir ./scans
```

## Output Structure

For each PDF `document.pdf`, the tool creates:

```
document/
├── images/
│   ├── page-001.png
│   ├── page-002.png
│   └── ...
├── document-md/
│   ├── pages_md/
│   │   ├── page_001.md
│   │   ├── page_002.md
│   │   └── ...
│   └── document.md  # Combined markdown
```

## How It Works

1. **PDF Discovery**: Recursively scan directories for PDF files
2. **Rendering**: Use `pdftoppm` to convert PDF pages to PNG
3. **Cropping**: Apply crop box to remove margins/headers
4. **OCR**: Run Tesseract OCR on cropped images
5. **Markdown**: Generate markdown with images and text

## Performance

On a typical 8-core system:

| Operation | Speed |
|-----------|-------|
| PDF → PNG | ~10-50 pages/sec |
| Crop | ~2000 images/sec |
| OCR | ~5-15 pages/sec (depends on content) |

## Troubleshooting

### Missing Dependencies

```bash
# Ubuntu/Debian
sudo apt-get install poppler-utils tesseract-ocr

# macOS
brew install poppler tesseract

# Fedora
sudo dnf install poppler-utils tesseract
```

### OCR Language Packs

```bash
# Install additional languages
sudo apt-get install tesseract-ocr-ind tesseract-ocr-chi-sim tesseract-ocr-fra
```

### Directory Permissions

```bash
# Ensure write access
chmod 755 /path/to/output/directory
```

## Development

### Project Structure

```
pdf-processor/
├── cmd/
│   └── pdf-processor/
│       └── main.go      # Main application
├── README.md
├── LICENSE
└── go.mod
```

### Run Locally

```bash
# Install
go install ./cmd/pdf-processor

# Run
./pdf-processor -dir ./docs
```

## License

MIT License - see [LICENSE](LICENSE) file for details.