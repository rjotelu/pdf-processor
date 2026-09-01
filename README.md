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
go build -o pdf-processor main.go
```

### Build Options

```bash
# Optimized build (smaller binary)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o pdf-processor main.go

# With debug symbols
go build -o pdf-processor main.go
```

## Usage

```bash
./pdf-processor -dir /path/to/pdfs -pdf-workers 4 -workers 8 -dpi 300 -lang eng
```

### Command Line Options

```
  -dir string        Directory to scan for PDF files (default: ".")
  -pdf-workers int   Number of PDF files to process concurrently (default: 2)
  -workers int       Number of parallel crop/ocr workers per PDF (default: CPU cores)
  -dpi int           PDF render DPI (default: 300)
  -x1 int            Crop box X1 (default: 154)
  -y1 int            Crop box Y1 (default: 236)
  -x2 int            Crop box X2 (default: 2392)
  -y2 int            Crop box Y2 (default: 3007)
  -lang string       Tesseract OCR language (default: "eng")
  -format string     Output format: md, txt, json (default: "md")
  -checkpoint string Path to checkpoint file for resume support
  -no-cleanup        Keep intermediate image files
  -v                 Enable verbose logging
```

## Examples

```bash
# Process all PDFs in current directory
./pdf-processor

# Process specific directory with 4 concurrent PDFs, 8 workers each
./pdf-processor -dir ~/Documents/PDFs -pdf-workers 4 -workers 8

# High DPI rendering (600 DPI)
./pdf-processor -dpi 600 -workers 4

# Indonesian language OCR
./pdf-processor -lang ind

# Output as JSON
./pdf-processor -format json

# Resume interrupted processing
./pdf-processor -dir ./scans -checkpoint progress.json

# Verbose output
./pdf-processor -v -dir ./scans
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

### JSON Output Format (`-format json`)

```json
{
  "title": "document",
  "exported": "2024-01-15T10:30:00",
  "total_pages": 42,
  "pages": [
    {
      "page_num": 1,
      "image": "../images/page-001.png",
      "text": "Extracted text content..."
    }
  ]
}
```

## How It Works

1. **PDF Discovery**: Recursively scan directories for PDF files
2. **Rendering**: Use `pdftoppm` to convert PDF pages to PNG
3. **Cropping**: Apply crop box to remove margins/headers (parallel)
4. **OCR**: Run Tesseract OCR on cropped images (parallel)
5. **Output**: Generate combined file (md/txt/json) + individual page files

## Resume Support

Use checkpoint file to resume interrupted processing:

```bash
# Start processing with checkpoint
./pdf-processor -dir ./large-collection -checkpoint progress.json

# If interrupted, just run the same command again
./pdf-processor -dir ./large-collection -checkpoint progress.json
# Already processed PDFs will be skipped automatically
```

Checkpoint file format (`progress.json`):
```json
{
  "processed_pdfs": ["doc1", "doc2", "doc3"],
  "processed_pages": {
    "doc4": [1, 2, 3]
  },
  "last_updated": "2024-01-15T10:30:00Z"
}
```

## Performance

On a typical 8-core system:

| Operation | Speed |
|-----------|-------|
| PDF → PNG | ~10-50 pages/sec |
| Crop | ~2000 images/sec |
| OCR | ~5-15 pages/sec (depends on content) |
| Concurrent PDFs | Linear scaling up to I/O limits |

### Performance Tips

- Use `-pdf-workers 2-4` for best throughput with multiple PDFs
- Set `-workers` to your CPU core count for OCR
- SSD storage significantly improves performance
- Lower DPI (150-200) for faster processing if quality allows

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

### Out of Memory

If processing very large PDFs:
- Reduce `-workers` to limit concurrent OCR processes
- Reduce `-pdf-workers` to limit concurrent PDFs
- Use lower `-dpi` setting

## License

MIT License - see [LICENSE](LICENSE) file for details.
