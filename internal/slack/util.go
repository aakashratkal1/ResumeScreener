package slack

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// decodeJSON decodes JSON from r into v.
func decodeJSON(r io.Reader, v any) error {
	return json.NewDecoder(r).Decode(v)
}

// newHTTPRequest is a thin wrapper for constructing context-aware HTTP requests.
func newHTTPRequest(ctx context.Context, method, url string, body io.Reader) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, method, url, body)
}

// httpClientImpl is the default net/http client used for response_url POSTs.
type httpClientImpl struct{}

func (c *httpClientImpl) Do(req *http.Request) (*http.Response, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	return client.Do(req)
}
