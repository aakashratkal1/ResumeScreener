package linkedin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

var (
	ErrInvalidURL     = errors.New("invalid LinkedIn profile URL")
	ErrProfilePrivate = errors.New("profile is private or unavailable")
	ErrScrapingFailed = errors.New("failed to scrape profile data")
	ErrRateLimited    = errors.New("rate limited by LinkedIn")
)

// Scraper handles LinkedIn profile scraping.
type Scraper struct {
	client  *http.Client
	timeout time.Duration
}

// NewScraper creates a new LinkedIn scraper with the specified timeout.
func NewScraper(timeout time.Duration) *Scraper {
	return &Scraper{
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				// Follow up to 10 redirects
				if len(via) >= 10 {
					return errors.New("too many redirects")
				}
				return nil
			},
		},
		timeout: timeout,
	}
}

// ValidateURL checks if the provided URL is a valid LinkedIn profile URL.
func ValidateURL(url string) bool {
	patterns := []string{
		`^https?://(?:www\.)?linkedin\.com/in/[a-zA-Z0-9_-]+/?$`,
		`^https?://(?:[a-z]{2}\.)?linkedin\.com/in/[a-zA-Z0-9_-]+/?$`,
	}

	for _, pattern := range patterns {
		matched, _ := regexp.MatchString(pattern, url)
		if matched {
			return true
		}
	}
	return false
}

// ScrapeProfile fetches and parses a LinkedIn profile from the given URL.
// Note: This is a basic implementation that works with public profiles.
// LinkedIn may block or rate-limit scraping attempts. For production use,
// consider using LinkedIn's official API with proper authentication.
func (s *Scraper) ScrapeProfile(ctx context.Context, profileURL string) (*Profile, error) {
	if !ValidateURL(profileURL) {
		return nil, fmt.Errorf("%w: %s", ErrInvalidURL, profileURL)
	}

	// Normalize URL
	normalizedURL := normalizeLinkedInURL(profileURL)

	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, normalizedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	// Set headers to mimic a browser request
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Connection", "keep-alive")

	// Execute request
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	switch resp.StatusCode {
	case http.StatusOK:
		// Success - continue parsing
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, ErrProfilePrivate
	case http.StatusTooManyRequests:
		return nil, ErrRateLimited
	case http.StatusNotFound:
		return nil, fmt.Errorf("%w: profile not found", ErrInvalidURL)
	default:
		return nil, fmt.Errorf("%w: HTTP %d", ErrScrapingFailed, resp.StatusCode)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	// Parse HTML
	profile, err := parseProfileHTML(string(body), normalizedURL)
	if err != nil {
		return nil, fmt.Errorf("parsing profile: %w", err)
	}

	profile.ScrapedAt = time.Now()
	return profile, nil
}

// normalizeLinkedInURL ensures the URL is in a standard format.
func normalizeLinkedInURL(url string) string {
	// Remove trailing slash
	url = strings.TrimSuffix(url, "/")

	// Ensure https
	if strings.HasPrefix(url, "http://") {
		url = strings.Replace(url, "http://", "https://", 1)
	}

	// Ensure www subdomain for consistency
	if !strings.Contains(url, "www.linkedin.com") {
		url = strings.Replace(url, "linkedin.com", "www.linkedin.com", 1)
	}

	return url
}

// parseProfileHTML extracts profile information from LinkedIn HTML.
// This is a simplified parser that looks for common HTML patterns and meta tags.
func parseProfileHTML(htmlContent, profileURL string) (*Profile, error) {
	profile := &Profile{
		ProfileURL: profileURL,
	}

	// Parse HTML document
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %w", err)
	}

	// Extract data from meta tags and structured data
	extractMetaTags(doc, profile)
	extractJSONLD(htmlContent, profile)

	// If we couldn't extract basic info, the profile might be private or blocked
	if profile.FullName == "" {
		return nil, ErrProfilePrivate
	}

	return profile, nil
}

// extractMetaTags extracts profile data from HTML meta tags.
func extractMetaTags(n *html.Node, profile *Profile) {
	if n.Type == html.ElementNode && n.Data == "meta" {
		var property, content string
		for _, attr := range n.Attr {
			if attr.Key == "property" || attr.Key == "name" {
				property = attr.Val
			}
			if attr.Key == "content" {
				content = attr.Val
			}
		}

		switch property {
		case "og:title", "twitter:title":
			if profile.FullName == "" {
				profile.FullName = cleanText(content)
			}
		case "og:description", "twitter:description", "description":
			if profile.Headline == "" {
				// LinkedIn often puts headline in description meta tag
				profile.Headline = cleanText(content)
			}
		}
	}

	// Recursively process child nodes
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		extractMetaTags(c, profile)
	}
}

// extractJSONLD attempts to extract structured data from JSON-LD scripts.
// LinkedIn includes structured data in some profile pages.
func extractJSONLD(htmlContent string, profile *Profile) {
	// Look for JSON-LD script tags
	scriptRegex := regexp.MustCompile(`<script type="application/ld\+json">(.*?)</script>`)
	matches := scriptRegex.FindAllStringSubmatch(htmlContent, -1)

	for _, match := range matches {
		if len(match) < 2 {
			continue
		}
		jsonData := match[1]

		// Extract name if not already set
		if profile.FullName == "" {
			nameRegex := regexp.MustCompile(`"name"\s*:\s*"([^"]+)"`)
			if nameMatch := nameRegex.FindStringSubmatch(jsonData); len(nameMatch) > 1 {
				profile.FullName = cleanText(nameMatch[1])
			}
		}

		// Extract job title
		if profile.Headline == "" {
			titleRegex := regexp.MustCompile(`"jobTitle"\s*:\s*"([^"]+)"`)
			if titleMatch := titleRegex.FindStringSubmatch(jsonData); len(titleMatch) > 1 {
				profile.Headline = cleanText(titleMatch[1])
			}
		}
	}
}

// cleanText removes extra whitespace and HTML entities.
func cleanText(text string) string {
	// Remove HTML entities
	text = html.UnescapeString(text)

	// Normalize whitespace
	text = strings.TrimSpace(text)
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")

	return text
}
