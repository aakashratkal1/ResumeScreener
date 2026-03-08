package slack

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// HTTPClient is the interface used by the downloader, allowing injection of
// a mock in tests.
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// FileDownloader downloads a Slack file by its file ID using the Slack Web API.
type FileDownloader struct {
	botToken   string
	httpClient HTTPClient
}

// NewFileDownloader creates a FileDownloader using the given Slack bot token.
func NewFileDownloader(botToken string) *FileDownloader {
	return &FileDownloader{
		botToken:   botToken,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// newFileDownloaderWithClient is for testing with a custom HTTP client.
func newFileDownloaderWithClient(botToken string, client HTTPClient) *FileDownloader {
	return &FileDownloader{botToken: botToken, httpClient: client}
}

// Download fetches the file content for the given Slack file ID.
// It calls files.info to get the private download URL, then downloads
// the bytes. Retries up to 3 times with exponential backoff on transient errors.
// Returns an error if the downloaded bytes are not a valid PDF.
func (d *FileDownloader) Download(ctx context.Context, fileID string) ([]byte, error) {
	url, err := d.getDownloadURL(ctx, fileID)
	if err != nil {
		return nil, fmt.Errorf("getting download URL for file %s: %w", fileID, err)
	}

	var data []byte
	delays := []time.Duration{time.Second, 2 * time.Second, 4 * time.Second}
	for attempt := 0; attempt <= 2; attempt++ {
		data, err = d.downloadURL(ctx, url)
		if err == nil {
			break
		}
		if attempt < 2 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delays[attempt]):
			}
		}
	}
	if err != nil {
		return nil, fmt.Errorf("downloading file %s after 3 attempts: %w", fileID, err)
	}

	if !bytes.HasPrefix(data, []byte("%PDF")) {
		return nil, fmt.Errorf("downloaded file %s is not a PDF (wrong magic bytes)", fileID)
	}
	return data, nil
}

// FindRecentPDFID returns the Slack file ID of the most recently shared PDF
// in channelID. Returns an error if no PDF files are found in the channel.
func (d *FileDownloader) FindRecentPDFID(ctx context.Context, channelID string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://slack.com/api/files.list?channel="+channelID+"&types=pdfs&count=5", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+d.botToken)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("files.list request: %w", err)
	}
	defer resp.Body.Close()

	var body struct {
		OK    bool `json:"ok"`
		Files []struct {
			ID string `json:"id"`
		} `json:"files"`
		Error string `json:"error"`
	}
	if err := decodeJSON(resp.Body, &body); err != nil {
		return "", fmt.Errorf("parsing files.list response: %w", err)
	}
	if !body.OK {
		return "", fmt.Errorf("files.list error: %s", body.Error)
	}
	if len(body.Files) == 0 {
		return "", fmt.Errorf("no PDF files found in this channel — please upload a resume first")
	}
	return body.Files[0].ID, nil
}

// FindPDFIDInThread returns the Slack file ID of the first PDF found in the
// given thread (identified by channelID + threadTS). It calls
// conversations.replies to enumerate messages in the thread and returns the
// first PDF file attachment encountered.
func (d *FileDownloader) FindPDFIDInThread(ctx context.Context, channelID, threadTS string) (string, error) {
	url := "https://slack.com/api/conversations.replies?channel=" + channelID + "&ts=" + threadTS
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+d.botToken)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("conversations.replies request: %w", err)
	}
	defer resp.Body.Close()

	var body struct {
		OK       bool `json:"ok"`
		Messages []struct {
			Files []struct {
				ID       string `json:"id"`
				Filetype string `json:"filetype"`
				MimeType string `json:"mimetype"`
			} `json:"files"`
		} `json:"messages"`
		Error string `json:"error"`
	}
	if err := decodeJSON(resp.Body, &body); err != nil {
		return "", fmt.Errorf("parsing conversations.replies response: %w", err)
	}
	if !body.OK {
		return "", fmt.Errorf("conversations.replies error: %s", body.Error)
	}
	for _, msg := range body.Messages {
		for _, f := range msg.Files {
			if f.Filetype == "pdf" || strings.Contains(f.MimeType, "pdf") {
				return f.ID, nil
			}
		}
	}
	return "", fmt.Errorf("no PDF found in this thread — please share a resume PDF in the thread first")
}

// getDownloadURL calls files.info to retrieve url_private_download.
func (d *FileDownloader) getDownloadURL(ctx context.Context, fileID string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://slack.com/api/files.info?file="+fileID, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+d.botToken)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("files.info request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("files.info returned HTTP %d", resp.StatusCode)
	}

	// Parse just the fields we need.
	var body struct {
		OK   bool `json:"ok"`
		File struct {
			URLPrivateDownload string `json:"url_private_download"`
		} `json:"file"`
		Error string `json:"error"`
	}
	if err := decodeJSON(resp.Body, &body); err != nil {
		return "", fmt.Errorf("parsing files.info response: %w", err)
	}
	if !body.OK {
		return "", fmt.Errorf("files.info error: %s", body.Error)
	}
	if body.File.URLPrivateDownload == "" {
		return "", fmt.Errorf("files.info returned empty download URL")
	}
	return body.File.URLPrivateDownload, nil
}

// downloadURL performs an authenticated GET and returns the response body.
func (d *FileDownloader) downloadURL(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+d.botToken)

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download returned HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading download body: %w", err)
	}
	return data, nil
}
