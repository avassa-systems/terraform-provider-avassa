package avassaapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Config describes how to construct a Client instance.
type Config struct {
	// BaseURL must point to the Avassa API endpoint, for example https://api.example.com.
	BaseURL string
	// Token is an optional bearer token. When HTTPClient is nil, the client will
	// construct a transport that injects the Authorization header using this token.
	Token string
	// Profile selects a named supctl profile to load configuration from. When set,
	// it takes precedence over BaseURL/Token.
	Profile string
	// ProfilePath is an optional override for the supctl profiles base directory.
	// When empty, LoadProfile resolves the base directory using environment variables
	// and XDG defaults.
	ProfilePath string
	// Timeout is applied to the constructed http.Client when HTTPClient is nil. If
	// zero, a default of 30 seconds is used.
	Timeout time.Duration
	// HTTPClient allows callers to supply a pre-configured client. When provided,
	// the Token and Timeout settings are ignored.
	HTTPClient *http.Client
}

// Client provides convenient helpers around the Avassa HTTP API.
type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
}

// RequestOptions customises a single API call.
type RequestOptions struct {
	// IfMatch sets the If-Match header when non-empty.
	IfMatch string
	// AllowNotFound suppresses APIError when the endpoint returns HTTP 404.
	AllowNotFound bool
}

// Result captures a successful HTTP response.
type Result struct {
	StatusCode int
	Body       []byte
	ETag       string
	NotFound   bool
}

// RequestExecutor represents a minimal client capable of executing Avassa API requests.
type RequestExecutor interface {
	Do(ctx context.Context, method, path string, payload []byte, opts RequestOptions) (*Result, error)
}

// APIError reports an unexpected HTTP status code.
type APIError struct {
	StatusCode int
	Message    string
	Method     string
	Endpoint   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s %s: status %d: %s", e.Method, e.Endpoint, e.StatusCode, e.Message)
}

// RequestError wraps failures occurring before receiving a response.
type RequestError struct {
	Err      error
	Method   string
	Endpoint string
}

func (e *RequestError) Error() string {
	return fmt.Sprintf("%s %s request failed: %v", e.Method, e.Endpoint, e.Err)
}

func (e *RequestError) Unwrap() error {
	return e.Err
}

// NewClient constructs a Client using the supplied configuration.
func NewClient(cfg Config) (*Client, error) {
	baseURL := ""
	token := ""

	// Resolve credentials within avassaapi so callers do not need to understand
	// environment variables, profiles, or default fallbacks.
	//
	// When cfg.HTTPClient is provided, the resolved token is intentionally ignored
	// by this client (callers are expected to handle auth in their transport), but
	// we still require credentials to be valid and present.
	resolvedBaseURL, resolvedToken, err := ResolveCredentials(cfg.Profile, cfg.ProfilePath, cfg.BaseURL, cfg.Token)
	if err != nil {
		return nil, err
	}
	baseURL = resolvedBaseURL
	token = resolvedToken

	trimmed := strings.TrimSpace(baseURL)
	if trimmed == "" {
		return nil, errors.New("base URL must be provided")
	}

	trimmed = strings.TrimRight(trimmed, "/")
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL %q: %w", baseURL, err)
	}

	if parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("base URL %q must include scheme and host", baseURL)
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout:   defaultTimeout(cfg.Timeout),
			Transport: newAuthTransport(token, http.DefaultTransport),
		}
	}

	return &Client{
		baseURL:    parsed,
		httpClient: httpClient,
	}, nil
}

// Do executes an HTTP request against the Avassa API.
func (c *Client) Do(ctx context.Context, method, path string, payload []byte, opts RequestOptions) (*Result, error) {
	if c == nil || c.httpClient == nil {
		return nil, &RequestError{Err: errors.New("client is not configured"), Method: method, Endpoint: path}
	}

	if ctx == nil {
		ctx = context.Background()
	}

	target, err := c.resolvePath(path)
	if err != nil {
		return nil, &RequestError{Err: err, Method: method, Endpoint: path}
	}

	endpoint := target.String()

	var body io.Reader
	if len(payload) > 0 {
		body = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return nil, &RequestError{Err: err}
	}

	if len(payload) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}

	if opts.IfMatch != "" {
		setIfMatch(req, opts.IfMatch)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &RequestError{Err: err, Method: method, Endpoint: endpoint}
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &Result{StatusCode: resp.StatusCode, ETag: extractETag(resp)}, &RequestError{Err: err, Method: method, Endpoint: endpoint}
	}

	etag := extractETag(resp)

	if resp.StatusCode >= http.StatusBadRequest {
		if opts.AllowNotFound && resp.StatusCode == http.StatusNotFound {
			return &Result{StatusCode: resp.StatusCode, Body: responseBody, ETag: etag, NotFound: true}, nil
		}

		detail := strings.TrimSpace(string(responseBody))
		if detail == "" {
			detail = resp.Status
		}

		return &Result{StatusCode: resp.StatusCode, Body: responseBody, ETag: etag}, &APIError{StatusCode: resp.StatusCode, Message: detail, Method: method, Endpoint: endpoint}
	}

	return &Result{StatusCode: resp.StatusCode, Body: responseBody, ETag: etag, NotFound: resp.StatusCode == http.StatusNotFound}, nil
}

func (c *Client) resolvePath(path string) (*url.URL, error) {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return nil, fmt.Errorf("request path cannot be empty")
	}

	// Allow callers to pass absolute URLs. If so, trust them.
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		return url.Parse(trimmed)
	}

	// Ensure we preserve query parameters by parsing as relative reference.
	relative, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid request path %q: %w", path, err)
	}

	return c.baseURL.ResolveReference(relative), nil
}

func defaultTimeout(value time.Duration) time.Duration {
	if value <= 0 {
		return 30 * time.Second
	}
	return value
}

// authTransport injects the Authorization header into each outgoing request.
type authTransport struct {
	token string
	base  http.RoundTripper
}

func newAuthTransport(token string, base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}

	return &authTransport{
		token: token,
		base:  base,
	}
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.token != "" {
		req.Header.Set("Authorization", "Bearer "+t.token)
	}

	return t.base.RoundTrip(req)
}

func extractETag(resp *http.Response) string {
	if resp == nil {
		return ""
	}

	if value := resp.Header.Get("ETag"); value != "" {
		return value
	}

	if value := resp.Header.Get("X-ETag"); value != "" {
		return value
	}

	return ""
}

func setIfMatch(req *http.Request, etag string) {
	if req == nil {
		return
	}

	clean := strings.TrimSpace(etag)
	if clean == "" {
		return
	}

	req.Header.Set("If-Match", clean)
}
