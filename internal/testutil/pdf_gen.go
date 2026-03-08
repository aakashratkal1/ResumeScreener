// Package testutil provides helpers for tests across the project.
package testutil

import (
	"bytes"
	"fmt"
	"strings"
)

// MakePDF creates a minimal but structurally valid PDF containing the given
// text. The resulting bytes can be passed to evaluation.ExtractPDFText in
// integration tests without hitting a real PDF file.
//
// The PDF uses only the standard Helvetica font (no embedding required) and
// splits the text across lines of up to 80 characters each to ensure the
// ledongthuc/pdf reader can extract it back.
func MakePDF(text string) []byte {
	// Build the page content stream: draw each line with BT/ET operators.
	var content strings.Builder
	content.WriteString("BT\n/F1 11 Tf\n72 720 Td\n12 TL\n")
	for _, line := range wrapLines(text, 80) {
		escaped := pdfEscapeString(line)
		content.WriteString(fmt.Sprintf("(%s) Tj T*\n", escaped))
	}
	content.WriteString("ET\n")

	stream := content.String()

	// Object 1: Catalog
	obj1 := "<< /Type /Catalog /Pages 2 0 R >>"
	// Object 2: Pages
	obj2 := "<< /Type /Pages /Kids [3 0 R] /Count 1 >>"
	// Object 3: Page
	obj3 := "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>"
	// Object 4: Content stream
	obj4 := fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream)
	// Object 5: Font
	obj5 := "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>"

	objs := []string{obj1, obj2, obj3, obj4, obj5}

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")

	offsets := make([]int, len(objs))
	for i, obj := range objs {
		offsets[i] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}

	xrefOffset := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(objs)+1)
	buf.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\n", len(objs)+1)
	fmt.Fprintf(&buf, "startxref\n%d\n%%%%EOF\n", xrefOffset)

	return buf.Bytes()
}

// CorruptedPDF returns bytes that start with the PDF magic header but are
// otherwise truncated/corrupt — useful for testing error-handling paths.
func CorruptedPDF() []byte {
	return []byte("%PDF-1.4\x00\x01\x02corrupt\xff\xfe")
}

// MinimalPDF returns the smallest byte slice that passes the magic-bytes check
// without being a parseable PDF. Suitable for handler-level tests that only
// need the upload to reach the evaluator.
func MinimalPDF() []byte {
	return []byte("%PDF-1.4 stub")
}

// wrapLines splits text into lines of at most maxLen runes.
func wrapLines(text string, maxLen int) []string {
	var lines []string
	for _, raw := range strings.Split(text, "\n") {
		runes := []rune(raw)
		for len(runes) > maxLen {
			lines = append(lines, string(runes[:maxLen]))
			runes = runes[maxLen:]
		}
		lines = append(lines, string(runes))
	}
	return lines
}

// pdfEscapeString escapes special characters for PDF string literals.
func pdfEscapeString(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "(", "\\(")
	s = strings.ReplaceAll(s, ")", "\\)")
	return s
}
