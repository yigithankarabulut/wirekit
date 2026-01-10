// Package httpx provides an HTTP client builder.
package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is an HTTP client interface.
type Client interface {
	Get(ctx context.Context, path string) (*Response, error)
	Post(ctx context.Context, path string, body any) (*Response, error)
	Put(ctx context.Context, path string, body any) (*Response, error)
	Patch(ctx context.Context, path string, body any) (*Response, error)
	Delete(ctx context.Context, path string) (*Response, error)
	Do(ctx context.Context, req *http.Request) (*Response, error)
	GetJSON(ctx context.Context, path string, dest any) error
	PostJSON(ctx context.Context, path string, body, dest any) error
}

// Response wraps http.Response with helper methods.
type Response struct {
	*http.Response
	body []byte
}

// Body returns the response body as bytes.
func (r *Response) Body() []byte {
	return r.body
}

// String returns the response body as string.
func (r *Response) String() string {
	return string(r.body)
}

// JSON unmarshals the response body into dest.
func (r *Response) JSON(dest any) error {
	return json.Unmarshal(r.body, dest)
}

// IsSuccess returns true if status code is 2xx.
func (r *Response) IsSuccess() bool {
	return r.StatusCode >= http.StatusOK && r.StatusCode < http.StatusMultipleChoices
}

// Builder builds an HTTP client.
type Builder struct {
	baseURL    string
	timeout    time.Duration
	headers    map[string]string
	retryCount int
	retryDelay time.Duration
	transport  http.RoundTripper
}

// NewBuilder creates a new HTTP client builder with sensible defaults.
func NewBuilder() *Builder {
	return &Builder{
		timeout:    30 * time.Second,
		headers:    make(map[string]string),
		retryCount: 0,
		retryDelay: time.Second,
	}
}

// WithBaseURL sets the base URL for all requests.
func (b *Builder) WithBaseURL(url string) *Builder {
	b.baseURL = url
	return b
}

// WithTimeout sets the request timeout.
// Default: 30 seconds
func (b *Builder) WithTimeout(timeout time.Duration) *Builder {
	b.timeout = timeout
	return b
}

// WithHeader adds a header to all requests.
func (b *Builder) WithHeader(key, value string) *Builder {
	b.headers[key] = value
	return b
}

// WithHeaders adds multiple headers to all requests.
func (b *Builder) WithHeaders(headers map[string]string) *Builder {
	for k, v := range headers {
		b.headers[k] = v
	}
	return b
}

// WithBearerToken sets the Authorization header with a Bearer token.
func (b *Builder) WithBearerToken(token string) *Builder {
	b.headers["Authorization"] = "Bearer " + token
	return b
}

// WithRetry sets retry configuration.
// Default: no retries
func (b *Builder) WithRetry(count int, delay time.Duration) *Builder {
	b.retryCount = count
	b.retryDelay = delay
	return b
}

// WithTransport sets a custom transport.
func (b *Builder) WithTransport(transport http.RoundTripper) *Builder {
	b.transport = transport
	return b
}

// Build creates the HTTP client.
func (b *Builder) Build() Client {
	transport := b.transport
	if transport == nil {
		transport = http.DefaultTransport
	}

	return &httpClient{
		baseURL:    b.baseURL,
		headers:    b.headers,
		retryCount: b.retryCount,
		retryDelay: b.retryDelay,
		client: &http.Client{
			Timeout:   b.timeout,
			Transport: transport,
		},
	}
}

// httpClient is an HTTP client implementation.
type httpClient struct {
	baseURL    string
	headers    map[string]string
	retryCount int
	retryDelay time.Duration
	client     *http.Client
}

// buildURL builds a URL with the base URL and the given path.
func (c *httpClient) buildURL(path string) string {
	if c.baseURL == "" {
		return path
	}
	return c.baseURL + path
}

func (c *httpClient) setHeaders(req *http.Request) {
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
}

// doWithRetry sends a request with retry logic.
func (c *httpClient) doWithRetry(ctx context.Context, req *http.Request) (*Response, error) {
	var lastErr error

	// Buffer the request body for potential retries
	var bodyBytes []byte
	if req.Body != nil {
		var err error
		bodyBytes, err = io.ReadAll(req.Body)
		_ = req.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("wirekit: failed to read request body: %w", err)
		}
	}

	for attempt := 0; attempt <= c.retryCount; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(c.retryDelay):
			}
		}

		// Restore request body for each attempt
		if bodyBytes != nil {
			req.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		}

		resp, err := c.client.Do(req.WithContext(ctx))
		if err != nil {
			lastErr = err
			continue
		}

		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		return &Response{Response: resp, body: body}, nil
	}

	return nil, fmt.Errorf("wirekit: request failed after %d attempts: %w", c.retryCount+1, lastErr)
}

// Do sends a request to the given path with the given body.
func (c *httpClient) Do(ctx context.Context, req *http.Request) (*Response, error) {
	c.setHeaders(req)
	return c.doWithRetry(ctx, req)
}

// Get sends a GET request to the given path.
func (c *httpClient) Get(ctx context.Context, path string) (*Response, error) {
	req, err := http.NewRequest(http.MethodGet, c.buildURL(path), nil)
	if err != nil {
		return nil, err
	}
	return c.Do(ctx, req)
}

// Post sends a POST request to the given path with the given body.
func (c *httpClient) Post(ctx context.Context, path string, body any) (*Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("wirekit: failed to marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(http.MethodPost, c.buildURL(path), bodyReader)
	if err != nil {
		return nil, err
	}
	return c.Do(ctx, req)
}

// Put sends a PUT request to the given path with the given body.
func (c *httpClient) Put(ctx context.Context, path string, body any) (*Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("wirekit: failed to marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(http.MethodPut, c.buildURL(path), bodyReader)
	if err != nil {
		return nil, err
	}
	return c.Do(ctx, req)
}

// Patch sends a PATCH request to the given path with the given body.
func (c *httpClient) Patch(ctx context.Context, path string, body any) (*Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("wirekit: failed to marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequest(http.MethodPatch, c.buildURL(path), bodyReader)
	if err != nil {
		return nil, err
	}
	return c.Do(ctx, req)
}

// Delete sends a DELETE request to the given path.
func (c *httpClient) Delete(ctx context.Context, path string) (*Response, error) {
	req, err := http.NewRequest(http.MethodDelete, c.buildURL(path), nil)
	if err != nil {
		return nil, err
	}
	return c.Do(ctx, req)
}

// GetJSON gets a JSON-encoded response and unmarshals the response into dest.
func (c *httpClient) GetJSON(ctx context.Context, path string, dest any) error {
	resp, err := c.Get(ctx, path)
	if err != nil {
		return err
	}
	if !resp.IsSuccess() {
		return fmt.Errorf("wirekit: request failed with status %d", resp.StatusCode)
	}
	return resp.JSON(dest)
}

// PostJSON posts a JSON-encoded body and unmarshals the response into dest.
func (c *httpClient) PostJSON(ctx context.Context, path string, body, dest any) error {
	resp, err := c.Post(ctx, path, body)
	if err != nil {
		return err
	}
	if !resp.IsSuccess() {
		return fmt.Errorf("wirekit: request failed with status %d", resp.StatusCode)
	}
	return resp.JSON(dest)
}
