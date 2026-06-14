// Package packagist is the library behind the packagist command line:
// the HTTP client, request shaping, and the typed data models for packagist.org.
//
// The Client paces requests, sets an honest User-Agent, and retries transient
// failures (429 and 5xx). No API key is required.
package packagist

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"sync"
	"time"
)

// DefaultUserAgent identifies the client to Packagist.
const DefaultUserAgent = "packagist/dev (+https://github.com/tamnd/packagist-cli)"

// Host is the site this client talks to.
const Host = "packagist.org"

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://packagist.org",
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Timeout:   15 * time.Second,
		Retries:   3,
	}
}

// Client talks to Packagist over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Search finds packages matching query. It returns at most limit items (pass 0 for default 10).
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Package, error) {
	n := limit
	if n <= 0 {
		n = 10
	}
	u := fmt.Sprintf("%s/search.json?q=%s&per_page=%d",
		c.cfg.BaseURL, neturl.QueryEscape(query), n)
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var resp searchResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode search: %w", err)
	}
	items := make([]Package, 0, len(resp.Results))
	for i, r := range resp.Results {
		items = append(items, Package{
			Rank:        i + 1,
			Name:        r.Name,
			Description: r.Description,
			Downloads:   r.Downloads.Total,
			Repository:  r.Repository,
			URL:         r.URL,
		})
	}
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items, nil
}

// Info fetches info for a single package by its vendor/package name.
func (c *Client) Info(ctx context.Context, name string) (Package, error) {
	u := fmt.Sprintf("%s/packages/%s.json", c.cfg.BaseURL, name)
	body, err := c.get(ctx, u)
	if err != nil {
		return Package{}, err
	}
	var resp packageResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return Package{}, fmt.Errorf("decode package: %w", err)
	}
	p := resp.Package
	return Package{
		Rank:        1,
		Name:        p.Name,
		Description: p.Description,
		Downloads:   p.Downloads.Total,
		Favers:      p.Favers,
		Repository:  p.Repository,
		URL:         "https://packagist.org/packages/" + p.Name,
	}, nil
}

// List returns all package names, optionally filtered by vendor.
// Pass an empty vendor string to list all packages (may be very large).
// limit clips the result; 0 means return all.
func (c *Client) List(ctx context.Context, vendor string, limit int) ([]ListEntry, error) {
	u := fmt.Sprintf("%s/packages/list.json", c.cfg.BaseURL)
	if vendor != "" {
		u += "?vendor=" + neturl.QueryEscape(vendor)
	}
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	var resp listResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode list: %w", err)
	}
	items := make([]ListEntry, 0, len(resp.PackageNames))
	for i, name := range resp.PackageNames {
		if limit > 0 && i >= limit {
			break
		}
		items = append(items, ListEntry{
			Rank: i + 1,
			Name: name,
			URL:  "https://packagist.org/packages/" + name,
		})
	}
	return items, nil
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	return b, err != nil, err
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	return min(time.Duration(attempt)*500*time.Millisecond, 5*time.Second)
}
