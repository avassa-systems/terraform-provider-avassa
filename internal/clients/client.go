package clients

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi"
)

type Client struct {
	Config ClientConfig
	API    *avassaapi.Client
	retry  retrySettings
}

type ClientConfig struct {
	BaseURL string
	Token   string
	Profile string
	// ProfilePath is an optional override for the supctl profiles base directory.
	ProfilePath string
	Timeout     time.Duration
	Retry       *RetryConfig
}

type RetryConfig struct {
	MaxAttempts     int
	InitialInterval time.Duration
	MaxInterval     time.Duration
	Multiplier      float64
}

type retrySettings struct {
	maxAttempts     int
	initialInterval time.Duration
	maxInterval     time.Duration
	multiplier      float64
}

const (
	defaultRetryAttempts     = 3
	defaultRetryInitialDelay = 200 * time.Millisecond
	defaultRetryMaxDelay     = 2 * time.Second
	defaultRetryMultiplier   = 2.0
)

type APIResponse struct {
	StatusCode int
	ETag       string
	Body       []byte
	NotFound   bool
}

var errClientNotConfigured = errors.New("avassa client is not configured")

func NewClient(config ClientConfig) (*Client, error) {
	apiClient, err := avassaapi.NewClient(avassaapi.Config{
		BaseURL:     config.BaseURL,
		Token:       config.Token,
		Profile:     config.Profile,
		ProfilePath: config.ProfilePath,
		Timeout:     config.Timeout,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Avassa API client: %w", err)
	}

	return &Client{
		Config: config,
		API:    apiClient,
		retry:  normaliseRetryConfig(config.Retry),
	}, nil
}

func (c *Client) Do(ctx context.Context, method string, path string, payload []byte, opts avassaapi.RequestOptions) (*APIResponse, error) {
	if c == nil || c.API == nil {
		return nil, errClientNotConfigured
	}

	if ctx == nil {
		ctx = context.Background()
	}

	var lastErr error
	for attempt := 1; attempt <= c.retry.maxAttempts; attempt++ {
		result, err := c.API.Do(ctx, method, path, payload, opts)
		if err == nil {
			return &APIResponse{
				StatusCode: result.StatusCode,
				ETag:       result.ETag,
				Body:       result.Body,
				NotFound:   result.NotFound,
			}, nil
		}

		lastErr = err
		if !shouldRetry(err) || attempt == c.retry.maxAttempts {
			return nil, err
		}

		delay := c.retry.backoffDuration(attempt)
		if delay <= 0 {
			continue
		}

		if err := sleepWithContext(ctx, delay); err != nil {
			return nil, err
		}
	}

	return nil, lastErr
}

func normaliseRetryConfig(cfg *RetryConfig) retrySettings {
	settings := retrySettings{
		maxAttempts:     defaultRetryAttempts,
		initialInterval: defaultRetryInitialDelay,
		maxInterval:     defaultRetryMaxDelay,
		multiplier:      defaultRetryMultiplier,
	}

	if cfg == nil {
		return settings
	}

	if cfg.MaxAttempts > 0 {
		settings.maxAttempts = cfg.MaxAttempts
	}
	if settings.maxAttempts < 1 {
		settings.maxAttempts = 1
	}

	if cfg.InitialInterval > 0 {
		settings.initialInterval = cfg.InitialInterval
	}

	if cfg.MaxInterval > 0 {
		settings.maxInterval = cfg.MaxInterval
	}
	if settings.initialInterval > settings.maxInterval {
		settings.maxInterval = settings.initialInterval
	}

	if cfg.Multiplier > 1 {
		settings.multiplier = cfg.Multiplier
	}

	return settings
}

func (r retrySettings) backoffDuration(attempt int) time.Duration {
	if r.maxAttempts <= 1 {
		return 0
	}

	if attempt < 1 {
		attempt = 1
	}

	delay := float64(r.initialInterval)
	for i := 1; i < attempt; i++ {
		delay *= r.multiplier
		if delay >= float64(r.maxInterval) {
			return r.maxInterval
		}
	}

	if delay <= 0 {
		return 0
	}

	computed := time.Duration(delay)
	if computed > r.maxInterval {
		return r.maxInterval
	}

	return computed
}

func shouldRetry(err error) bool {
	if err == nil {
		return false
	}

	var reqErr *avassaapi.RequestError
	if errors.As(err, &reqErr) {
		return true
	}

	var apiErr *avassaapi.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusTooManyRequests,
			http.StatusRequestTimeout,
			http.StatusBadGateway,
			http.StatusServiceUnavailable,
			http.StatusGatewayTimeout,
			http.StatusInternalServerError:
			return true
		}
	}

	return false
}

func sleepWithContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
