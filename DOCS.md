# PDF Processor - Multi-GPU Version

Parallel PDF to cropped Markdown converter with GPU acceleration support.

## Overview

This project provides **three binary variants** for PDF processing:

| Binary | GPU Support | Target Hardware |
|--------|-------------|-----------------|
| `pdf-processor-cpu` | None | All systems |
| `pdf-processor-cuda` | NVIDIA CUDA | NVIDIA GPUs (Compute Capability 6.0+) |
| `pdf-processor-rocm` | AMD ROCm | AMD GPUs (RDNA/GFX9+) |

## Features

- **Parallel PDF processing** with configurable worker count
- **GPU-accelerated image cropping** (CUDA/ROCm versions)
- **PDF to PNG rendering** via `pdftoppm` (poppler-utils)
- **OCR processing** via Tesseract
- **Markdown output** with embedded images

## Quick Start

```bash
# Download binaries
wget https://github.com/rjotelu/pdf-processor-cuda/releases/latest/pdf-processor-cuda
wget https://github.com/rjotelu/pdf-processor-rocm/releases/latest/pdf-processor-rocm
wget https://github.com/rjotelu/pdf-processor-cpu/releases/latest/pdf-processor-cpu

# Make executable
chmod +x pdf-processor-*

# Process PDFs
./pdf-processor-cuda -dir ./my_pdfs -workers 8
```

## Build from Source

### Prerequisites

```bash
# System dependencies
sudo apt-get install poppler-utils tesseract-ocr gcc

# CUDA version requires:
# - CUDA Toolkit 12.x
# - nvidia-cuda-toolkit

# ROCm version requires:
# - ROCm 5.x+
# - hipcc compiler
```

### Build Scripts

```bash
# CPU version (portable)
go build -o bin/pdf-processor-cpu ./cmd/

# CUDA version
gcc -shared -fPIC -o gpu_lib/libgpu_crop.so gpu_lib/gpu_crop.cu
CGO_ENABLED=1 go build -tags cuda -o bin/pdf-processor-cuda ./cmd/

# ROCm version
gcc -shared -fPIC -o gpu_lib/libgpu_crop_rocm.so gpu_lib/gpu_crop_rocm.c
CGO_ENABLED=1 go build -tags rocm -o bin/pdf-processor-rocm ./cmd/
```

## Usage

```bash
pdf-processor [options] -dir /path/to/pdfs

Options:
  -dir        Directory to scan for PDF files
  -workers    Number of parallel workers (default: CPU cores)
  -pdf-workers Number of concurrent PDF conversions (default: 2)
  -dpi        Render DPI (default: 300)
  -x1,-y1     Crop bounding box top-left (default: 154, 236)
  -x2,-y2     Crop bounding box bottom-right (default: 2392, 3007)
  -lang       OCR language (default: eng)
  -v          Verbose logging
```

## Repository Structure

```
pdf-processor-cuda/         # CUDA version
├── cmd/
│   ├── main.go            # Main application
│   └── gpu_cuda.go        # CUDA CGO bindings
├── gpu_lib/
│   └── libgpu_crop.so     # GPU library
├── build.sh               # Build script
└── README.md              # This file

pdf-processor-rocm/         # ROCm version
├── cmd/
│   ├── main.go            # Main application
│   └── gpu_rocm.go        # ROCm CGO bindings
├── gpu_lib/
│   └── libgpu_crop_rocm.so
├── build.sh
└── README.md

pdf-processor-cpu/          # CPU version (in original repo)
└── cmd/
    └── main.go            # Pure Go
```

## GPU Acceleration Details

### CUDA Implementation

The GPU crop operation uses CUDA kernels:

```cuda
// In gpu_lib/gpu_crop.cu (to be implemented)
__global__ void crop_kernel(unsigned char* src, unsigned char* dst,
    int src_w, int src_h, int dst_w, int dst_y, int offset_x, int offset_y) {
    int x = blockIdx.x * blockDim.x + threadIdx.x;
    int y = blockIdx.y * blockDim.y + threadIdx.y;
    // Parallel pixel crop operation
}
```

### ROCm Implementation

Uses HIP (CUDA-like) for AMD GPUs:

```hip
// In gpu_lib/gpu_crop_rocm.c (to be implemented)
extern "C" __global__ void crop_kernel(...) {
    // Similar to CUDA but for AMD
}
```

## Output Format

The tool produces this directory structure for each PDF:

```
my_pdf/
├── images/
│   ├── page-001.png
│   └── page-002.png
└── my_pdf-md/
    ├── pages_md/
    │   ├── page_001.md
    │   └── page_002.md
    └── my_pdf.md      # Combined markdown
```

## License

MIT License - See LICENSE file