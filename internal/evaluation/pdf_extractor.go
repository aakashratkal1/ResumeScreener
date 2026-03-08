package evaluation

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ledongthuc/pdf"
)

// ExtractionResult holds the extracted text and quality metadata.
type ExtractionResult struct {
	Text      string
	PageCount int
	Quality   float64 // 0.0–1.0; values below 0.5 indicate poor extraction
}

// ExtractPDFText extracts plain text from raw PDF bytes.
// The provided context controls the extraction timeout.
func ExtractPDFText(ctx context.Context, data []byte) (*ExtractionResult, error) {
	if err := validatePDFMagicBytes(data); err != nil {
		return nil, err
	}

	type result struct {
		res *ExtractionResult
		err error
	}
	ch := make(chan result, 1)

	go func() {
		res, err := extract(data)
		ch <- result{res, err}
	}()

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("pdf extraction timed out after %s", contextDeadlineRemaining(ctx))
	case r := <-ch:
		return r.res, r.err
	}
}

// DefaultExtractionTimeout is the recommended timeout for PDF extraction.
const DefaultExtractionTimeout = 5 * time.Second

// validatePDFMagicBytes checks the %PDF magic bytes at the start of the file.
func validatePDFMagicBytes(data []byte) error {
	if len(data) < 4 || !bytes.HasPrefix(data, []byte("%PDF")) {
		return fmt.Errorf("invalid PDF: file does not start with %%PDF magic bytes")
	}
	return nil
}

// extract performs the actual PDF text extraction.
func extract(data []byte) (*ExtractionResult, error) {
	r := bytes.NewReader(data)

	pdfReader, err := pdf.NewReader(r, int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("failed to open pdf: %w", err)
	}

	pageCount := pdfReader.NumPage()
	var sb strings.Builder

	for i := 1; i <= pageCount; i++ {
		page := pdfReader.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			// Skip unreadable pages rather than failing entirely.
			continue
		}
		sb.WriteString(text)
		sb.WriteString("\n")
	}

	extracted := sb.String()
	quality := assessQuality(extracted)

	return &ExtractionResult{
		Text:      extracted,
		PageCount: pageCount,
		Quality:   quality,
	}, nil
}

// assessQuality returns a 0–1 quality score for the extracted text.
// A score below 0.5 suggests the PDF may be image-based or corrupt.
func assessQuality(text string) float64 {
	text = strings.TrimSpace(text)
	length := len(text)

	if length == 0 {
		return 0.0
	}
	if length < 100 {
		return 0.2
	}

	// Count printable ASCII + common Unicode letters.
	printable := 0
	for _, r := range text {
		if r >= 32 && r < 127 {
			printable++
		} else if r > 127 {
			// Non-ASCII but valid Unicode — still meaningful.
			printable++
		}
	}

	ratio := float64(printable) / float64(len([]rune(text)))
	if ratio < 0.7 {
		return 0.3
	}
	if length < 500 {
		return 0.6
	}
	return 0.9
}

func contextDeadlineRemaining(ctx context.Context) string {
	if dl, ok := ctx.Deadline(); ok {
		return time.Until(dl).Truncate(time.Millisecond).String()
	}
	return "unknown"
}

// MinAcceptableQuality is the threshold below which extraction is considered unreliable.
const MinAcceptableQuality = 0.5

// QualityWarning describes a degraded-extraction condition.
type QualityWarning struct {
	Quality float64
	Reason  string
}

func (w *QualityWarning) Error() string {
	return fmt.Sprintf("low extraction quality (%.2f): %s", w.Quality, w.Reason)
}

// ValidateExtractionQuality returns a *QualityWarning when the extraction result
// is below MinAcceptableQuality. Returns nil when quality is acceptable.
// Callers treat this as a warning, not a hard failure — extracted text is still
// returned so the caller can decide whether to proceed or abort.
func ValidateExtractionQuality(res *ExtractionResult) *QualityWarning {
	if res.Quality >= MinAcceptableQuality {
		return nil
	}
	var reason string
	switch {
	case res.Quality == 0.0:
		reason = "no text could be extracted; PDF may be image-based or corrupt"
	case res.Quality < 0.3:
		reason = "very little text extracted; PDF may contain mostly images or non-standard encoding"
	default:
		reason = "extracted text is short or contains a high proportion of non-printable characters"
	}
	return &QualityWarning{Quality: res.Quality, Reason: reason}
}
