// Package quanta is the library behind the quanta command: the HTTP client,
// request shaping, and the typed data models for Quanta Magazine.
//
// Quanta Magazine exposes a standard WordPress REST API at
// www.quantamagazine.org/wp-json/wp/v2/. All endpoints are public and require
// no API key.
package quanta

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const defaultBase = "https://www.quantamagazine.org"

// DefaultUserAgent identifies the client to Quanta Magazine.
const DefaultUserAgent = "quanta/dev (+https://github.com/tamnd/quanta-cli)"

// Config holds constructor parameters for Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   defaultBase,
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   5,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the Quanta Magazine WordPress REST API.
type Client struct {
	http      *http.Client
	userAgent string
	baseURL   string
	rate      time.Duration
	retries   int
	last      time.Time
}

// NewClient returns a Client configured from cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		http:      &http.Client{Timeout: cfg.Timeout},
		userAgent: cfg.UserAgent,
		baseURL:   strings.TrimRight(cfg.BaseURL, "/"),
		rate:      cfg.Rate,
		retries:   cfg.Retries,
	}
}

// Latest returns the most recent articles, page is 1-based.
func (c *Client) Latest(ctx context.Context, limit, page int) ([]Article, error) {
	if limit <= 0 {
		limit = 10
	}
	if page <= 0 {
		page = 1
	}
	params := url.Values{}
	params.Set("per_page", strconv.Itoa(limit))
	params.Set("page", strconv.Itoa(page))
	params.Set("_fields", "id,date,title,excerpt,link,tags")

	rawURL := c.baseURL + "/wp-json/wp/v2/posts?" + params.Encode()
	var posts []wpPost
	if err := c.getJSON(ctx, rawURL, &posts); err != nil {
		return nil, err
	}
	articles := make([]Article, len(posts))
	for i, p := range posts {
		articles[i] = postToArticle(p)
	}
	return articles, nil
}

// Search searches articles by query string.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Article, error) {
	if limit <= 0 {
		limit = 10
	}
	params := url.Values{}
	params.Set("search", query)
	params.Set("per_page", strconv.Itoa(limit))
	params.Set("_fields", "id,date,title,excerpt,link,tags")

	rawURL := c.baseURL + "/wp-json/wp/v2/posts?" + params.Encode()
	var posts []wpPost
	if err := c.getJSON(ctx, rawURL, &posts); err != nil {
		return nil, err
	}
	articles := make([]Article, len(posts))
	for i, p := range posts {
		articles[i] = postToArticle(p)
	}
	return articles, nil
}

// Article fetches a single article by URL or slug.
// If urlOrSlug starts with "http", it is used as the article link to look up
// via search; otherwise it is treated as a slug.
func (c *Client) Article(ctx context.Context, urlOrSlug string) (Article, error) {
	// Derive slug from full URL or treat as slug directly.
	slug := urlOrSlug
	if strings.HasPrefix(urlOrSlug, "http") {
		u, err := url.Parse(urlOrSlug)
		if err != nil {
			return Article{}, fmt.Errorf("invalid url: %w", err)
		}
		// slug is the last non-empty path segment
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		slug = parts[len(parts)-1]
	}

	params := url.Values{}
	params.Set("slug", slug)
	params.Set("_fields", "id,date,title,excerpt,link,tags")

	rawURL := c.baseURL + "/wp-json/wp/v2/posts?" + params.Encode()
	var posts []wpPost
	if err := c.getJSON(ctx, rawURL, &posts); err != nil {
		return Article{}, err
	}
	if len(posts) == 0 {
		return Article{}, fmt.Errorf("article not found: %s", urlOrSlug)
	}
	return postToArticle(posts[0]), nil
}

// Topics returns tags/topics, ordered by count descending.
func (c *Client) Topics(ctx context.Context, limit int) ([]Tag, error) {
	if limit <= 0 {
		limit = 20
	}
	params := url.Values{}
	params.Set("per_page", strconv.Itoa(limit))
	params.Set("orderby", "count")
	params.Set("order", "desc")
	params.Set("hide_empty", "true")

	rawURL := c.baseURL + "/wp-json/wp/v2/tags?" + params.Encode()
	var wptags []wpTag
	if err := c.getJSON(ctx, rawURL, &wptags); err != nil {
		return nil, err
	}
	tags := make([]Tag, len(wptags))
	for i, t := range wptags {
		tags[i] = tagToTag(t)
	}
	return tags, nil
}

// ── transport ─────────────────────────────────────────────────────────────────

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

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
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.rate <= 0 {
		return
	}
	if wait := c.rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func (c *Client) getJSON(ctx context.Context, rawURL string, v any) error {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("decode %s: %w", rawURL, err)
	}
	return nil
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
