package evaluation

import (
	"context"
	"testing"
	"time"
)

func TestValidatePDFMagicBytes(t *testing.T) {
	tests := []struct {
		name    string
		data    []byte
		wantErr bool
	}{
		{"valid magic bytes", []byte("%PDF-1.4 dummy"), false},
		{"empty", []byte{}, true},
		{"wrong header", []byte("PK\x03\x04"), true},
		{"too short", []byte("%PD"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePDFMagicBytes(tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("validatePDFMagicBytes() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAssessQuality(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		wantMin float64
		wantMax float64
	}{
		{"empty", "", 0.0, 0.0},
		{"very short", "Hi", 0.1, 0.3},
		{"short but printable", "John Smith, Software Engineer", 0.1, 0.3},
		{"long printable text", "John Smith is a senior software engineer with 10 years of experience in distributed systems. He has worked at multiple Fortune 500 companies and led teams of 15+ engineers. His expertise includes Go, Kubernetes, and cloud infrastructure. He holds a BS in Computer Science from MIT.", 0.5, 0.7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := assessQuality(tt.text)
			if q < tt.wantMin || q > tt.wantMax {
				t.Errorf("assessQuality() = %.2f, want [%.2f, %.2f]", q, tt.wantMin, tt.wantMax)
			}
		})
	}
}

func TestValidateExtractionQuality(t *testing.T) {
	t.Run("good quality returns nil", func(t *testing.T) {
		res := &ExtractionResult{Quality: 0.9}
		if w := ValidateExtractionQuality(res); w != nil {
			t.Errorf("expected nil warning, got %v", w)
		}
	})

	t.Run("zero quality returns warning with reason", func(t *testing.T) {
		res := &ExtractionResult{Quality: 0.0}
		w := ValidateExtractionQuality(res)
		if w == nil {
			t.Fatal("expected warning, got nil")
		}
		if w.Quality != 0.0 {
			t.Errorf("Quality = %v, want 0.0", w.Quality)
		}
	})

	t.Run("below threshold returns warning", func(t *testing.T) {
		res := &ExtractionResult{Quality: 0.3}
		if w := ValidateExtractionQuality(res); w == nil {
			t.Error("expected warning for quality 0.3")
		}
	})
}

func TestExtractPDFText_InvalidMagic(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := ExtractPDFText(ctx, []byte("not a pdf"))
	if err == nil {
		t.Error("expected error for non-PDF data")
	}
}

func TestExtractPDFText_Timeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	// Give context time to expire.
	time.Sleep(5 * time.Millisecond)

	_, err := ExtractPDFText(ctx, []byte("%PDF-1.4"))
	if err == nil {
		t.Error("expected timeout error")
	}
}
