package linkedin

import (
	"context"
	"testing"
	"time"
)

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name  string
		url   string
		valid bool
	}{
		{
			name:  "valid https URL",
			url:   "https://www.linkedin.com/in/johndoe",
			valid: true,
		},
		{
			name:  "valid http URL",
			url:   "http://www.linkedin.com/in/johndoe",
			valid: true,
		},
		{
			name:  "valid URL without www",
			url:   "https://linkedin.com/in/johndoe",
			valid: true,
		},
		{
			name:  "valid URL with trailing slash",
			url:   "https://www.linkedin.com/in/johndoe/",
			valid: true,
		},
		{
			name:  "valid URL with locale",
			url:   "https://uk.linkedin.com/in/johndoe",
			valid: true,
		},
		{
			name:  "invalid URL - not linkedin",
			url:   "https://www.facebook.com/johndoe",
			valid: false,
		},
		{
			name:  "invalid URL - company page",
			url:   "https://www.linkedin.com/company/acme",
			valid: false,
		},
		{
			name:  "invalid URL - empty",
			url:   "",
			valid: false,
		},
		{
			name:  "invalid URL - malformed",
			url:   "not-a-url",
			valid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateURL(tt.url)
			if result != tt.valid {
				t.Errorf("ValidateURL(%q) = %v, want %v", tt.url, result, tt.valid)
			}
		})
	}
}

func TestNormalizeLinkedInURL(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "add https",
			input:    "http://www.linkedin.com/in/johndoe",
			expected: "https://www.linkedin.com/in/johndoe",
		},
		{
			name:     "remove trailing slash",
			input:    "https://www.linkedin.com/in/johndoe/",
			expected: "https://www.linkedin.com/in/johndoe",
		},
		{
			name:     "add www subdomain",
			input:    "https://linkedin.com/in/johndoe",
			expected: "https://www.linkedin.com/in/johndoe",
		},
		{
			name:     "already normalized",
			input:    "https://www.linkedin.com/in/johndoe",
			expected: "https://www.linkedin.com/in/johndoe",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizeLinkedInURL(tt.input)
			if result != tt.expected {
				t.Errorf("normalizeLinkedInURL(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestProfileToText(t *testing.T) {
	profile := &Profile{
		FullName:  "John Doe",
		Headline:  "Senior Software Engineer",
		Location:  "San Francisco, CA",
		About:     "Passionate software engineer with 10+ years of experience",
		ProfileURL: "https://www.linkedin.com/in/johndoe",
		Experience: []Experience{
			{
				Title:       "Senior Software Engineer",
				Company:     "Tech Corp",
				Location:    "San Francisco, CA",
				StartDate:   "Jan 2020",
				EndDate:     "",
				Description: "Leading backend development team",
				Duration:    "4 years",
			},
		},
		Education: []Education{
			{
				School:      "Stanford University",
				Degree:      "Bachelor of Science",
				FieldOfStudy: "Computer Science",
				StartDate:   "2010",
				EndDate:     "2014",
			},
		},
		Skills:    []string{"Go", "Python", "Kubernetes"},
		Languages: []string{"English", "Spanish"},
		ScrapedAt: time.Now(),
	}

	text := profile.ToText()

	// Check that key information is present
	requiredFields := []string{
		"John Doe",
		"Senior Software Engineer",
		"San Francisco, CA",
		"Passionate software engineer",
		"Tech Corp",
		"Stanford University",
		"Go",
		"Python",
		"Kubernetes",
		"English",
		"Spanish",
	}

	for _, field := range requiredFields {
		if !contains(text, field) {
			t.Errorf("ToText() missing expected field: %q", field)
		}
	}

	// Check for section headers
	sections := []string{"SUMMARY", "EXPERIENCE", "EDUCATION", "SKILLS", "LANGUAGES"}
	for _, section := range sections {
		if !contains(text, section) {
			t.Errorf("ToText() missing section: %q", section)
		}
	}
}

func TestScrapeProfile_InvalidURL(t *testing.T) {
	scraper := NewScraper(5 * time.Second)
	ctx := context.Background()

	_, err := scraper.ScrapeProfile(ctx, "https://www.facebook.com/johndoe")
	if err == nil {
		t.Error("expected error for invalid URL, got nil")
	}
	if err != ErrInvalidURL {
		t.Errorf("expected ErrInvalidURL, got %v", err)
	}
}

func TestCleanText(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "remove extra whitespace",
			input:    "  Hello   World  ",
			expected: "Hello World",
		},
		{
			name:     "normalize newlines",
			input:    "Hello\n\n\nWorld",
			expected: "Hello World",
		},
		{
			name:     "handle HTML entities",
			input:    "Hello &amp; Goodbye",
			expected: "Hello & Goodbye",
		},
		{
			name:     "handle quotes",
			input:    "&quot;Hello&quot;",
			expected: "\"Hello\"",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cleanText(tt.input)
			if result != tt.expected {
				t.Errorf("cleanText(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 &&
			(s[0:len(substr)] == substr ||
			(len(s) > len(substr) && contains(s[1:], substr)))))
}
