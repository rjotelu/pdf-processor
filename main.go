package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Config holds all user parameters
type Config struct {
	RootDir    string
	PDFWorkers int
	Workers    int
	DPI        int
	CropX1     int
	CropY1     int
	CropX2     int
	CropY2     int
	Lang       string
	Verbose    bool
}

type PDFTask struct {
	ID         int
	PDFPath    string
	RelPath    string
	BaseName   string
	ParentDir  string
	ImagesDir  string
	MDDir      string
	PagesMDDir string
	Pages      []string
}

type SubImager interface {
	SubImage(r image.Rectangle) image.Image
}

func main() {
	var cfg Config
	flag.StringVar(&cfg.RootDir, "dir", ".", "Directory to scan for PDF files (can be relative or absolute)")
	flag.IntVar(&cfg.PDFWorkers, "pdf-workers", 2, "Number of PDF files to convert concurrently")
	flag.IntVar(&cfg.Workers, "workers", runtime.NumCPU(), "Number of parallel workers for Cropping & OCR")
	flag.IntVar(&cfg.DPI, "dpi", 300, "Resolution (DPI) for rendering PDF pages to PNG")
	flag.IntVar(&cfg.CropX1, "x1", 154, "Crop bounding box top-left X coordinate")
	flag.IntVar(&cfg.CropY1, "y1", 236, "Crop bounding box top-left Y coordinate")
	flag.IntVar(&cfg.CropX2, "x2", 2392, "Crop bounding box bottom-right X coordinate")
	flag.IntVar(&cfg.CropY2, "y2", 3007, "Crop bounding box bottom-right Y coordinate")
	flag.StringVar(&cfg.Lang, "lang", "eng", "Tesseract OCR language (e.g. eng, ind)")
	flag.BoolVar(&cfg.Verbose, "v", false, "Enable verbose logging")
	flag.Parse()

	// Resolve absolute path for RootDir
	absRoot, err := filepath.Abs(cfg.RootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving directory %s: %v\n", cfg.RootDir, err)
		os.Exit(1)
	}
	cfg.RootDir = absRoot

	fmt.Println("================================================================================")
	fmt.Println("             MASSIVE PARALLEL PDF TO CROPPED MARKDOWN CONVERTER (GO)            ")
	fmt.Println("================================================================================")
	fmt.Printf("[*] Root Directory     : %s\n", cfg.RootDir)
	fmt.Printf("[*] CPU Cores / Workers: %d (PDF Concurrent: %d, Page Workers: %d)\n", runtime.NumCPU(), cfg.PDFWorkers, cfg.Workers)
	fmt.Printf("[*] Render DPI         : %d DPI\n", cfg.DPI)
	fmt.Printf("[*] Crop Coordinates   : (%d, %d) -> (%d, %d) [Size: %dx%d px]\n",
		cfg.CropX1, cfg.CropY1, cfg.CropX2, cfg.CropY2, cfg.CropX2-cfg.CropX1+1, cfg.CropY2-cfg.CropY1+1)
	fmt.Printf("[*] OCR Language       : %s\n", cfg.Lang)
	fmt.Println("--------------------------------------------------------------------------------")

	// Verify required CLI tools
	checkDependencies()

	startTime := time.Now()

	// STEP 1: Discovery & Enumeration
	fmt.Println("\n[PHASE 1] Scanning directory for PDF files & folders...")
	pdfTasks, folderMap := discoverPDFs(cfg.RootDir)

	if len(pdfTasks) == 0 {
		fmt.Printf("[!] No PDF files found in %s\n", cfg.RootDir)
		return
	}

	fmt.Printf("[+] Discovered %d PDF file(s) across %d folder(s):\n\n", len(pdfTasks), len(folderMap))
	for folder, files := range folderMap {
		fmt.Printf("    📁 Folder: %s (%d PDF%s)\n", folder, len(files), plural(len(files)))
		for _, f := range files {
			fileInfo, _ := os.Stat(f.PDFPath)
			sizeMB := float64(fileInfo.Size()) / (1024 * 1024)
			fmt.Printf("       📄 %s (%.2f MB)\n", filepath.Base(f.PDFPath), sizeMB)
		}
	}
	fmt.Println("--------------------------------------------------------------------------------")

	// STEP 2 to 6: Process each PDF
	totalPDFs := len(pdfTasks)
	var totalPagesRendered int64
	var totalPagesCropped int64
	var totalPagesOCR int64

	fmt.Printf("\n[PHASE 2-5] Starting Parallel Processing Pipeline for %d PDF(s)...\n\n", totalPDFs)

	for i, task := range pdfTasks {
		pdfStartTime := time.Now()
		fmt.Printf("================================================================================\n")
		fmt.Printf("[%d/%d] Processing: %s\n", i+1, totalPDFs, task.BaseName)
		fmt.Printf("       PDF Location   : %s\n", task.PDFPath)
		fmt.Printf("       PNG Output Dir : %s\n", task.ImagesDir)
		fmt.Printf("       MD Output Dir  : %s\n", task.MDDir)
		fmt.Printf("================================================================================\n")

		// Create directories
		if err := os.MkdirAll(task.ImagesDir, 0755); err != nil {
			fmt.Printf("[!] Failed to create image dir %s: %v\n", task.ImagesDir, err)
			continue
		}
		if err := os.MkdirAll(task.PagesMDDir, 0755); err != nil {
			fmt.Printf("[!] Failed to create MD dir %s: %v\n", task.PagesMDDir, err)
			continue
		}

		// STEP 2: Convert PDF to PNG
		fmt.Printf("  -> [Step 2] Rendering PDF to PNG at %d DPI...\n", cfg.DPI)
		pngFiles, err := renderPDFToPNG(task.PDFPath, task.ImagesDir, cfg.DPI, cfg.Verbose)
		if err != nil {
			fmt.Printf("     [!] Error rendering PDF: %v\n", err)
			continue
		}
		atomic.AddInt64(&totalPagesRendered, int64(len(pngFiles)))
		fmt.Printf("     [✓] Rendered %d pages into %s\n", len(pngFiles), task.ImagesDir)

		// STEP 3: Parallel Crop
		fmt.Printf("  -> [Step 3] Cropping %d PNG images in parallel with %d workers...\n", len(pngFiles), cfg.Workers)
		cropStart := time.Now()
		croppedCount := cropImagesParallel(pngFiles, cfg, cfg.Workers)
		atomic.AddInt64(&totalPagesCropped, int64(croppedCount))
		fmt.Printf("     [✓] Successfully cropped %d/%d images in %v\n", croppedCount, len(pngFiles), time.Since(cropStart).Round(time.Millisecond))

		// STEP 4 & 5: Parallel OCR to Markdown
		fmt.Printf("  -> [Step 4 & 5] Performing OCR & generating Markdown with %d workers...\n", cfg.Workers)
		ocrStart := time.Now()
		ocrResults := ocrToMarkdownParallel(task, pngFiles, cfg, cfg.Workers)
		atomic.AddInt64(&totalPagesOCR, int64(len(ocrResults)))
		fmt.Printf("     [✓] Generated %d Markdown pages in %s in %v\n",
			len(ocrResults), task.PagesMDDir, time.Since(ocrStart).Round(time.Millisecond))

		// Generate Combined Master Markdown
		masterMDPath := filepath.Join(task.MDDir, task.BaseName+".md")
		err = generateCombinedMarkdown(task.BaseName, masterMDPath, ocrResults)
		if err == nil {
			fmt.Printf("     [✓] Combined Markdown generated: %s\n", masterMDPath)
		} else {
			fmt.Printf("     [!] Error generating combined MD: %v\n", err)
		}

		fmt.Printf("  [✓] PDF Completed in %v\n\n", time.Since(pdfStartTime).Round(time.Second))
	}

	// Final Summary
	elapsed := time.Since(startTime)
	fmt.Println("================================================================================")
	fmt.Println("                          PROCESSING COMPLETED SUMMARY                          ")
	fmt.Println("================================================================================")
	fmt.Printf("Total PDFs Processed   : %d\n", totalPDFs)
	fmt.Printf("Total Pages Rendered   : %d\n", totalPagesRendered)
	fmt.Printf("Total Pages Cropped    : %d\n", totalPagesCropped)
	fmt.Printf("Total Pages OCR to MD  : %d\n", totalPagesOCR)
	fmt.Printf("Total Elapsed Time     : %v\n", elapsed.Round(time.Millisecond))
	if totalPagesOCR > 0 && elapsed.Seconds() > 0 {
		fmt.Printf("Overall Speed          : %.2f pages/sec\n", float64(totalPagesOCR)/elapsed.Seconds())
	}
	fmt.Println("================================================================================")
}

func checkDependencies() {
	tools := []string{"pdftoppm", "tesseract"}
	missing := []string{}
	for _, tool := range tools {
		if _, err := exec.LookPath(tool); err != nil {
			missing = append(missing, tool)
		}
	}
	if len(missing) > 0 {
		fmt.Fprintf(os.Stderr, "[!] Missing required system tool(s): %s\n", strings.Join(missing, ", "))
		fmt.Fprintf(os.Stderr, "    Please install with: sudo apt-get install poppler-utils tesseract-ocr\n")
		os.Exit(1)
	}
}

func discoverPDFs(rootDir string) ([]*PDFTask, map[string][]*PDFTask) {
	var tasks []*PDFTask
	folderMap := make(map[string][]*PDFTask)
	id := 0

	filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(d.Name()), ".pdf") {
			id++
			base := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))
			parentDir := filepath.Dir(path)
			relParent, _ := filepath.Rel(rootDir, parentDir)
			if relParent == "." {
				relParent = filepath.Base(rootDir)
			}

			// Output folder structures:
			// Images: <ParentDir>/<BaseName>/images
			// MD:     <ParentDir>/<BaseName>-md
			imagesDir := filepath.Join(parentDir, base, "images")
			mdDir := filepath.Join(parentDir, base+"-md")
			pagesMDDir := filepath.Join(mdDir, "pages_md")

			task := &PDFTask{
				ID:         id,
				PDFPath:    path,
				RelPath:    path,
				BaseName:   base,
				ParentDir:  parentDir,
				ImagesDir:  imagesDir,
				MDDir:      mdDir,
				PagesMDDir: pagesMDDir,
			}
			tasks = append(tasks, task)
			folderMap[relParent] = append(folderMap[relParent], task)
		}
		return nil
	})

	return tasks, folderMap
}

func renderPDFToPNG(pdfPath, outDir string, dpi int, verbose bool) ([]string, error) {
	prefix := filepath.Join(outDir, "page")
	cmd := exec.Command("pdftoppm", "-png", "-r", strconv.Itoa(dpi), pdfPath, prefix)
	if verbose {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	files, err := filepath.Glob(filepath.Join(outDir, "page-*.png"))
	if err != nil || len(files) == 0 {
		files, _ = filepath.Glob(filepath.Join(outDir, "*.png"))
	}

	sortImagePaths(files)
	return files, nil
}

func cropImagesParallel(pngFiles []string, cfg Config, numWorkers int) int {
	cropRect := image.Rect(cfg.CropX1, cfg.CropY1, cfg.CropX2+1, cfg.CropY2+1)
	expectedW := cropRect.Dx()
	expectedH := cropRect.Dy()

	type cropJob struct {
		Path string
	}

	jobs := make(chan cropJob, len(pngFiles))
	for _, p := range pngFiles {
		jobs <- cropJob{Path: p}
	}
	close(jobs)

	var successCount int64
	var wg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				err := cropSingleImage(job.Path, cropRect, expectedW, expectedH)
				if err == nil {
					atomic.AddInt64(&successCount, 1)
				} else if cfg.Verbose {
					fmt.Printf("     [!] Crop error on %s: %v\n", filepath.Base(job.Path), err)
				}
			}
		}()
	}

	wg.Wait()
	return int(successCount)
}

func cropSingleImage(filePath string, targetRect image.Rectangle, targetW, targetH int) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	img, err := png.Decode(file)
	file.Close()
	if err != nil {
		return err
	}

	bounds := img.Bounds()
	// Check if already cropped
	if bounds.Dx() == targetW && bounds.Dy() == targetH && bounds.Min.X == 0 && bounds.Min.Y == 0 {
		return nil
	}

	var cropped image.Image
	actualCropRect := bounds.Intersect(targetRect)

	if sub, ok := img.(SubImager); ok {
		cropped = sub.SubImage(actualCropRect)
	} else {
		dst := image.NewRGBA(image.Rect(0, 0, actualCropRect.Dx(), actualCropRect.Dy()))
		draw.Draw(dst, dst.Bounds(), img, actualCropRect.Min, draw.Src)
		cropped = dst
	}

	tmpFile := filePath + ".tmp"
	outFile, err := os.Create(tmpFile)
	if err != nil {
		return err
	}

	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	err = enc.Encode(outFile, cropped)
	outFile.Close()
	if err != nil {
		os.Remove(tmpFile)
		return err
	}

	return os.Rename(tmpFile, filePath)
}

type PageResult struct {
	PageNum  int
	FileName string
	Text     string
}

func ocrToMarkdownParallel(task *PDFTask, pngFiles []string, cfg Config, numWorkers int) []*PageResult {
	type ocrJob struct {
		Index    int
		PageNum  int
		FilePath string
	}

	rePage := regexp.MustCompile(`page-0*(\d+)\.png`)

	jobs := make(chan ocrJob, len(pngFiles))
	for i, p := range pngFiles {
		pageNum := i + 1
		matches := rePage.FindStringSubmatch(filepath.Base(p))
		if len(matches) > 1 {
			if num, err := strconv.Atoi(matches[1]); err == nil {
				pageNum = num
			}
		}
		jobs <- ocrJob{
			Index:    i,
			PageNum:  pageNum,
			FilePath: p,
		}
	}
	close(jobs)

	var mu sync.Mutex
	var results []*PageResult
	var wg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				text, err := runTesseract(job.FilePath, cfg.Lang)
				if err != nil {
					text = fmt.Sprintf("[OCR Error: %v]", err)
				}

				imgRelPath := fmt.Sprintf("../images/%s", filepath.Base(job.FilePath))
				mdContent := fmt.Sprintf("# Page %d\n\n![Page %d](%s)\n\n%s\n",
					job.PageNum, job.PageNum, imgRelPath, strings.TrimSpace(text))

				mdFileName := fmt.Sprintf("page_%03d.md", job.PageNum)
				mdPath := filepath.Join(task.PagesMDDir, mdFileName)
				_ = os.WriteFile(mdPath, []byte(mdContent), 0644)

				mu.Lock()
				results = append(results, &PageResult{
					PageNum:  job.PageNum,
					FileName: filepath.Base(job.FilePath),
					Text:     text,
				})
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	sort.Slice(results, func(i, j int) bool {
		return results[i].PageNum < results[j].PageNum
	})

	return results
}

func runTesseract(imgPath, lang string) (string, error) {
	cmd := exec.Command("tesseract", imgPath, "stdout", "-l", lang)
	var out bytes.Buffer
	var errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("%v: %s", err, errOut.String())
	}
	return out.String(), nil
}

func generateCombinedMarkdown(title, outPath string, pages []*PageResult) error {
	var sb strings.Builder
	now := time.Now().Format("2006-01-02 15:04:05")

	sb.WriteString(fmt.Sprintf("# %s\n\n", title))
	sb.WriteString(fmt.Sprintf("> OCR Exported on %s | Total Pages: %d\n\n", now, len(pages)))
	sb.WriteString("---\n\n")

	for _, p := range pages {
		sb.WriteString(fmt.Sprintf("## Page %d\n\n", p.PageNum))
		sb.WriteString(fmt.Sprintf("![Page %d](images/%s)\n\n", p.PageNum, p.FileName))
		if strings.TrimSpace(p.Text) != "" {
			sb.WriteString(strings.TrimSpace(p.Text))
			sb.WriteString("\n\n")
		}
		sb.WriteString("---\n\n")
	}

	return os.WriteFile(outPath, []byte(sb.String()), 0644)
}

func sortImagePaths(paths []string) {
	re := regexp.MustCompile(`page-0*(\d+)\.png`)
	sort.Slice(paths, func(i, j int) bool {
		m1 := re.FindStringSubmatch(filepath.Base(paths[i]))
		m2 := re.FindStringSubmatch(filepath.Base(paths[j]))
		if len(m1) > 1 && len(m2) > 1 {
			n1, _ := strconv.Atoi(m1[1])
			n2, _ := strconv.Atoi(m2[1])
			return n1 < n2
		}
		return paths[i] < paths[j]
	})
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
