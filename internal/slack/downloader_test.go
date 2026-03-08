package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// mockHTTPClient records calls and returns preset responses.
type mockHTTPClient struct {
	responses []*http.Response
	errors    []error
	callCount int
}

func (m *mockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	i := m.callCount
	m.callCount++
	if i >= len(m.responses) {
		return nil, io.EOF
	}
	err := error(nil)
	if i < len(m.errors) {
		err = m.errors[i]
	}
	return m.responses[i], err
}

func jsonBody(v any) io.ReadCloser {
	b, _ := json.Marshal(v)
	return io.NopCloser(bytes.NewReader(b))
}

func filesInfoOK(url string) *http.Response {
	return &http.Response{
		StatusCode: 200,
		Body: jsonBody(map[string]any{
			"ok": true,
			"file": map[string]string{
				"url_private_download": url,
			},
		}),
	}
}

func pdfResponse() *http.Response {
	return &http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(bytes.NewReader([]byte("%PDF-1.4 test content"))),
	}
}

func TestDownloader_SuccessfulDownload(t *testing.T) {
	mock := &mockHTTPClient{
		responses: []*http.Response{
			filesInfoOK("https://example.com/file.pdf"),
			pdfResponse(),
		},
	}
	d := newFileDownloaderWithClient("xoxb-test", mock)
	data, err := d.Download(context.Background(), "F123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Errorf("expected PDF data, got: %q", data[:10])
	}
	if mock.callCount != 2 {
		t.Errorf("expected 2 HTTP calls (files.info + download), got %d", mock.callCount)
	}
}

func TestDownloader_FilesInfoError(t *testing.T) {
	mock := &mockHTTPClient{
		responses: []*http.Response{
			{
				StatusCode: 200,
				Body: jsonBody(map[string]any{
					"ok":    false,
					"error": "not_authed",
				}),
			},
		},
	}
	d := newFileDownloaderWithClient("xoxb-test", mock)
	_, err := d.Download(context.Background(), "F999")
	if err == nil {
		t.Fatal("expected error from files.info API error")
	}
}

func TestDownloader_Non200DownloadRetriesAndFails(t *testing.T) {
	// files.info succeeds, but download returns 500 three times.
	mock := &mockHTTPClient{
		responses: []*http.Response{
			filesInfoOK("https://example.com/file.pdf"),
			{StatusCode: 500, Body: io.NopCloser(bytes.NewReader(nil))},
			{StatusCode: 500, Body: io.NopCloser(bytes.NewReader(nil))},
			{StatusCode: 500, Body: io.NopCloser(bytes.NewReader(nil))},
		},
	}
	d := newFileDownloaderWithClient("xoxb-test", mock)
	_, err := d.Download(context.Background(), "F123")
	if err == nil {
		t.Fatal("expected error after 3 failed download attempts")
	}
	// 1 files.info + 3 download attempts = 4 total
	if mock.callCount != 4 {
		t.Errorf("callCount = %d, want 4", mock.callCount)
	}
}

func TestDownloader_NonPDFContentRejected(t *testing.T) {
	mock := &mockHTTPClient{
		responses: []*http.Response{
			filesInfoOK("https://example.com/file.pdf"),
			{
				StatusCode: 200,
				Body:       io.NopCloser(bytes.NewReader([]byte("this is not a pdf"))),
			},
		},
	}
	d := newFileDownloaderWithClient("xoxb-test", mock)
	_, err := d.Download(context.Background(), "F123")
	if err == nil {
		t.Fatal("expected error for non-PDF content")
	}
}

func TestDownloader_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	mock := &mockHTTPClient{} // no responses needed — context already done
	d := newFileDownloaderWithClient("xoxb-test", mock)
	_, err := d.Download(ctx, "F123")
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
}
