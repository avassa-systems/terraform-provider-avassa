// Package clients contains the per-object API clients used by the provider's
// resources and data sources. Everything except this file is generated.
package clients

import (
	"time"

	avassasdk "github.com/avassa-systems/avassa-go-sdk"
)

// ClientConfig holds the provider-level configuration for building a Client.
// Empty values fall back to the environment, see avassasdk.ResolveCredentials.
type ClientConfig struct {
	BaseURL     string
	Token       string
	Profile     string
	ProfilePath string
	// Timeout per request; zero selects the SDK default.
	Timeout time.Duration
	// UserAgent for API requests; empty selects the SDK default.
	UserAgent string
}

// Client is the Avassa API client. It is passed as ProviderData to all
// resources and data sources.
type Client = avassasdk.Client

// NewClient constructs a Client from provider configuration.
func NewClient(cfg ClientConfig) (*Client, error) {
	return avassasdk.NewClient(avassasdk.Config{
		BaseURL:     cfg.BaseURL,
		Token:       cfg.Token,
		Profile:     cfg.Profile,
		ProfilePath: cfg.ProfilePath,
		Timeout:     cfg.Timeout,
		UserAgent:   cfg.UserAgent,
	})
}
