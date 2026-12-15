package docparse

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// PDFImage — растеризованная страница PDF
type PDFImage struct {
	Data []byte
	MIME string
}

// maxPDFPages — сколько первых страниц растеризуем (защита от гигантских файлов)
const maxPDFPages = 5

// RasterizeOptions настраивает подготовку страниц PDF.
type RasterizeOptions struct {
	MaxPages int
	DPI      int
}

// RasterizePDF конвертирует первые страницы PDF в PNG через poppler (pdftoppm)
// с параметрами по умолчанию (5 страниц, 150 dpi).
func RasterizePDF(pdf []byte) ([]PDFImage, error) {
	return RasterizePDFWithOptions(pdf, RasterizeOptions{})
}

// RasterizePDFWithOptions конвертирует первые страницы PDF в PNG через poppler.
// Нужно потому, что провайдеры со зрением не принимают PDF как изображение.
func RasterizePDFWithOptions(pdf []byte, opts RasterizeOptions) ([]PDFImage, error) {
	maxPages := opts.MaxPages
	if maxPages <= 0 || maxPages > maxPDFPages {
		maxPages = maxPDFPages
	}
	dpi := opts.DPI
	if dpi < 100 || dpi > 300 {
		dpi = 150
	}
	dir, err := os.MkdirTemp("", "aimed-pdf-*")
	if err != nil {
		return nil, fmt.Errorf("pdf: temp dir: %w", err)
	}
	defer os.RemoveAll(dir)

	in := filepath.Join(dir, "in.pdf")
	if err := os.WriteFile(in, pdf, 0o600); err != nil {
		return nil, fmt.Errorf("pdf: write: %w", err)
	}

	prefix := filepath.Join(dir, "page")
	cmd := exec.Command("pdftoppm", "-png", "-r", fmt.Sprint(dpi),
		"-f", "1", "-l", fmt.Sprint(maxPages), in, prefix)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pdf: pdftoppm: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}

	matches, err := filepath.Glob(prefix + "-*.png")
	if err != nil {
		return nil, err
	}
	// pdftoppm дополняет номер страницы нулями до одной ширины, поэтому
	// лексикографической сортировки достаточно для страниц 1..maxPDFPages
	sort.Strings(matches)
	if len(matches) == 0 {
		return nil, fmt.Errorf("pdf: не удалось растеризовать страницы")
	}

	out := make([]PDFImage, 0, len(matches))
	for _, m := range matches {
		b, err := os.ReadFile(m)
		if err != nil {
			return nil, err
		}
		out = append(out, PDFImage{Data: b, MIME: "image/png"})
	}
	return out, nil
}
