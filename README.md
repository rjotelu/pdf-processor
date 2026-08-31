# PDF Processor (Go) ⚡

Massive Parallel PDF to PNG Converter, Coordinate-based Image Cropper, and OCR to Markdown Generator built in Go.

## 🚀 Features

- **Automated Directory & File Discovery**: Recursively scans folders, counting and categorizing all PDF files with sizes.
- **High-Performance PDF to PNG Rendering**: Renders PDF pages to high-resolution PNGs at configurable DPI (default 300 DPI) using `pdftoppm`.
- **Massive Parallel Image Cropping**: Sub-pixel / pixel-exact coordinate cropping using Go goroutines and `image` standard library across all CPU cores.
- **Multi-threaded OCR to Markdown**: Runs Tesseract OCR concurrently to extract clean text and generate per-page `.md` files as well as master combined Markdown documents.
- **Zero Heavy Go Dependencies**: Uses pure Go standard library for image manipulation, concurrency, and CLI handling.

---

## 📋 Prerequisites

Ensure `pdftoppm` (part of `poppler-utils`) and `tesseract-ocr` are installed:

```bash
# Ubuntu / Debian
sudo apt-get update && sudo apt-get install -y poppler-utils tesseract-ocr
```

---

## 🛠️ Build & Installation

```bash
git clone https://github.com/rjotelu/pdf-processor.git
cd pdf-processor
go build -o pdf-processor main.go
chmod +x pdf-processor
```

---

## 📖 Usage

### 1. Basic Run (Current Directory)
```bash
./pdf-processor
```

### 2. Specify Target Directory
```bash
./pdf-processor -dir /path/to/pdf/folder
```

### 3. Custom Concurrency & Coordinates
```bash
./pdf-processor \
  -dir "/path/to/CIS_Benchmarks" \
  -workers 12 \
  -pdf-workers 2 \
  -dpi 300 \
  -x1 154 -y1 236 -x2 2392 -y2 3007 \
  -lang eng
```

---

## ⚙️ CLI Flags

| Flag | Type | Default | Description |
| :--- | :--- | :--- | :--- |
| `-dir` | `string` | `.` | Directory containing PDF files / subfolders |
| `-workers` | `int` | `NumCPU` | Concurrency worker count for cropping & OCR |
| `-pdf-workers` | `int` | `2` | Number of PDFs to process concurrently |
| `-dpi` | `int` | `300` | Resolution DPI for PDF to PNG conversion |
| `-x1` | `int` | `154` | Crop bounding box top-left X |
| `-y1` | `int` | `236` | Crop bounding box top-left Y |
| `-x2` | `int` | `2392` | Crop bounding box bottom-right X |
| `-y2` | `int` | `3007` | Crop bounding box bottom-right Y |
| `-lang` | `string` | `eng` | Tesseract OCR language |
| `-v` | `bool` | `false` | Enable verbose debugging output |

---

## 📂 Output Structure

For each PDF file (e.g. `Document.pdf`):
```
├── Document.pdf
├── Document/
│   └── images/
│       ├── page-001.png
│       └── page-002.png
└── Document-md/
    ├── pages_md/
    │   ├── page_001.md
    │   └── page_002.md
    └── Document.md (Combined Master Document)
```

---

## 📄 License
MIT License - Copyright (c) 2026 rjotelu
