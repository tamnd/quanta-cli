package quanta_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tamnd/quanta-cli/quanta"
)

func newTestClient(baseURL string) *quanta.Client {
	cfg := quanta.DefaultConfig()
	cfg.BaseURL = baseURL
	cfg.Rate = 0
	return quanta.NewClient(cfg)
}

func TestLatest(t *testing.T) {
	posts := []map[string]any{
		{
			"id":   1,
			"date": "2024-01-15T09:00:00",
			"title": map[string]any{
				"rendered": "Black Holes and Quantum Gravity",
			},
			"excerpt": map[string]any{
				"rendered": "<p>Scientists discover new connections.</p>",
			},
			"link": "https://www.quantamagazine.org/black-holes-20240115/",
			"tags": []int{},
		},
	}
	body, _ := json.Marshal(posts)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	articles, err := c.Latest(context.Background(), 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 1 {
		t.Fatalf("got %d articles, want 1", len(articles))
	}
	a := articles[0]
	if a.ID != 1 {
		t.Errorf("ID = %d, want 1", a.ID)
	}
	if a.Title != "Black Holes and Quantum Gravity" {
		t.Errorf("Title = %q", a.Title)
	}
	if a.Date != "2024-01-15" {
		t.Errorf("Date = %q, want 2024-01-15", a.Date)
	}
	if a.Excerpt != "Scientists discover new connections." {
		t.Errorf("Excerpt = %q", a.Excerpt)
	}
	if a.URL != "https://www.quantamagazine.org/black-holes-20240115/" {
		t.Errorf("URL = %q", a.URL)
	}
}

func TestSearch(t *testing.T) {
	posts := []map[string]any{
		{
			"id":   42,
			"date": "2024-03-10T12:00:00",
			"title": map[string]any{
				"rendered": "Quantum Entanglement Explained",
			},
			"excerpt": map[string]any{
				"rendered": "<p>A deep dive into quantum physics.</p>",
			},
			"link": "https://www.quantamagazine.org/quantum-entanglement-20240310/",
			"tags": []int{},
		},
	}
	body, _ := json.Marshal(posts)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("search") == "" {
			t.Error("expected search param")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	articles, err := c.Search(context.Background(), "quantum", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 1 {
		t.Fatalf("got %d articles, want 1", len(articles))
	}
	if articles[0].ID != 42 {
		t.Errorf("ID = %d, want 42", articles[0].ID)
	}
}

func TestArticleBySlug(t *testing.T) {
	posts := []map[string]any{
		{
			"id":   99,
			"date": "2024-05-01T08:00:00",
			"title": map[string]any{
				"rendered": "The Mystery of Dark Matter",
			},
			"excerpt": map[string]any{
				"rendered": "<p>Physicists probe the dark universe.</p>",
			},
			"link": "https://www.quantamagazine.org/dark-matter-20240501/",
			"tags": []int{},
		},
	}
	body, _ := json.Marshal(posts)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("slug") == "" {
			t.Error("expected slug param")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	a, err := c.Article(context.Background(), "dark-matter-20240501")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != 99 {
		t.Errorf("ID = %d, want 99", a.ID)
	}
}

func TestArticleByURL(t *testing.T) {
	posts := []map[string]any{
		{
			"id":   77,
			"date": "2024-06-10T10:00:00",
			"title": map[string]any{
				"rendered": "How Prime Numbers Protect Your Data",
			},
			"excerpt": map[string]any{
				"rendered": "<p>Cryptography relies on number theory.</p>",
			},
			"link": "https://www.quantamagazine.org/primes-20240610/",
			"tags": []int{},
		},
	}
	body, _ := json.Marshal(posts)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	a, err := c.Article(context.Background(), "https://www.quantamagazine.org/primes-20240610/")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != 77 {
		t.Errorf("ID = %d, want 77", a.ID)
	}
}

func TestTopics(t *testing.T) {
	tags := []map[string]any{
		{"id": 10, "name": "Physics", "count": 200, "link": "https://www.quantamagazine.org/tag/physics/"},
		{"id": 11, "name": "Mathematics", "count": 150, "link": "https://www.quantamagazine.org/tag/mathematics/"},
	}
	body, _ := json.Marshal(tags)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	topics, err := c.Topics(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) != 2 {
		t.Fatalf("got %d topics, want 2", len(topics))
	}
	if topics[0].Name != "Physics" {
		t.Errorf("Name = %q, want Physics", topics[0].Name)
	}
	if topics[0].Count != 200 {
		t.Errorf("Count = %d, want 200", topics[0].Count)
	}
}

func TestStripHTML(t *testing.T) {
	// Tested indirectly via Latest with HTML excerpts.
	posts := []map[string]any{
		{
			"id":   1,
			"date": "2024-01-01T00:00:00",
			"title": map[string]any{
				"rendered": "<strong>Bold</strong> &amp; &#8220;Quoted&#8221;",
			},
			"excerpt": map[string]any{
				"rendered": "<p>Some &nbsp; text here.</p>",
			},
			"link": "https://www.quantamagazine.org/test/",
			"tags": []int{},
		},
	}
	body, _ := json.Marshal(posts)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	articles, err := c.Latest(context.Background(), 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if articles[0].Title != "Bold & “Quoted”" {
		t.Errorf("Title = %q", articles[0].Title)
	}
}

func TestRetryOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	cfg := quanta.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := quanta.NewClient(cfg)

	start := time.Now()
	articles, err := c.Latest(context.Background(), 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 0 {
		t.Errorf("got %d articles, want 0", len(articles))
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}
