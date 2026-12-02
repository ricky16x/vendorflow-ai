package ai

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/ledongthuc/pdf"
)

const (
	maxExtractedPages = 10
	maxExtractedChars = 12000
)

// ExtractPDFText extracts plain text locally from PDF bytes.
// Returns an error if the PDF cannot be parsed or contains no readable text (e.g. scanned/image-only PDF).
func ExtractPDFText(data []byte) (string, error) {
	if len(data) == 0 {
		return "", fmt.Errorf("PDF file is empty")
	}
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("failed to parse PDF: %w", err)
	}

	numPages := reader.NumPage()
	if numPages == 0 {
		return "", fmt.Errorf("scanned or empty PDF detected: OCR is not supported")
	}

	limit := numPages
	if limit > maxExtractedPages {
		limit = maxExtractedPages
	}

	var b strings.Builder
	for i := 1; i <= limit; i++ {
		page := reader.Page(i)
		if page.V.IsNull() {
			continue
		}
		txt, err := page.GetPlainText(nil)
		if err != nil {
			continue
		}
		trimmed := strings.TrimSpace(txt)
		if trimmed != "" {
			b.WriteString(fmt.Sprintf("[Page %d]\n%s\n", i, trimmed))
		}
		if b.Len() >= maxExtractedChars {
			break
		}
	}

	out := strings.TrimSpace(b.String())
	if len(out) < 15 {
		return "", fmt.Errorf("scanned or image-only PDF detected: no readable text found and OCR is not supported")
	}

	if len(out) > maxExtractedChars {
		out = out[:maxExtractedChars]
	}
	return out, nil
}
