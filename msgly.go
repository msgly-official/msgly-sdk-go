package msgly

import (
	"net/http"
	"strings"
	"time"
)

// Config represents the configuration for the Msgly API client.
type Config struct {
	BaseURL      string
	ClientID     string
	ClientSecret string
	HTTPClient   *http.Client // Optional HTTP client, defaults to a standard client with 30s timeout
}

// Client represents the Msgly API client.
type Client struct {
	baseURL      string
	httpClient   *http.Client
	tokenManager *tokenManager

	Message  *MessageService
	Template *TemplateService
}

// New creates a new instance of the Msgly API client.
func New(cfg Config) *Client {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{
			Timeout: 30 * time.Second,
		}
	}

	// Ensure baseURL doesn't end with a trailing slash
	baseURL := strings.TrimRight(cfg.BaseURL, "/")

	client := &Client{
		baseURL:    baseURL,
		httpClient: cfg.HTTPClient,
	}

	client.tokenManager = &tokenManager{
		clientID:     cfg.ClientID,
		clientSecret: cfg.ClientSecret,
		baseURL:      baseURL,
		httpClient:   cfg.HTTPClient,
	}

	client.Message = &MessageService{client: client}
	client.Template = &TemplateService{client: client}

	return client
}
