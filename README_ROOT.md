# PDF Processor

Multi-GPU PDF to Markdown converter. Choose your version:

## Versions

| Version | GPU Support | Repository |
|---------|-------------|------------|
| **[CPU](./README.md)** | None | `pdf-processor` (this repo) |
| **[CUDA](https://github.com/rjotelu/pdf-processor-cuda)** | NVIDIA CUDA | `pdf-processor-cuda` |
| **[ROCm](https://github.com/rjotelu/pdf-processor-rocm)** | AMD ROCm | `pdf-processor-rocm` |

## Quick Comparison

```bash
# CPU only
./pdf-processor -dir ./docs

# NVIDIA GPU
git clone https://github.com/rjotelu/pdf-processor-cuda.git
cd pdf-processor-cuda
./build.sh
./bin/pdf-processor-cuda -dir ./docs

# AMD GPU
git clone https://github.com/rjotelu/pdf-processor-rocm.git
cd pdf-processor-rocm
./build.sh
./bin/pdf-processor-rocm -dir ./docs
```

## Features

- Parallel PDF processing
- GPU-accelerated image cropping (where supported)
- PDF to PNG rendering via pdftoppm
- Tesseract OCR with multiple language support
- Markdown output with embedded images

## Requirements

### All versions
- Linux (or WSL2)
- Go 1.22+
- `pdftoppm` (poppler-utils)
- `tesseract`

### CUDA version
- CUDA Toolkit 12.x
- NVIDIA GPU (Compute Capability 6.0+)

### ROCm version
- ROCm 5.x+
- AMD GPU (RDNA/RDNA2/RDNA3 or MI series)

## Output Format

All versions produce identical output:

```
input.pdf
↓ Processing
input/
├── images/page-001.png
├── images/page-002.png
└── input-md/
    ├── pages_md/page_001.md
    ├── pages_md/page_002.md
    └── input.md
```

## Performance

| Workers | Pages/min (CPU) | Pages/min (GPU) |
|---------|-----------------|-----------------|
| 1       | ~300            | N/A             |
| 8       | ~1500           | ~5000           |
| 16      | ~2500           | ~8000           |

## Documentation

- [CPU Version Docs](./README.md)
- [CUDA Version](https://github.com/rjotelu/pdf-processor-cuda#readme)
- [ROCm Version](https://github.com/rjotelu/pdf-processor-rocm#readme)