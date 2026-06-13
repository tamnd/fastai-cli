package fastai_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/fastai-cli/fastai"
)

// rssXML wraps items in a minimal valid RSS 2.0 feed.
func rssXML(items string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:media="http://search.yahoo.com/mrss/">
  <channel>
` + items + `
  </channel>
</rss>`
}

func singleItem(title, link, pubDate, creator, category, description string) string {
	return `<item>
  <title>` + title + `</title>
  <link>` + link + `</link>
  <pubDate>` + pubDate + `</pubDate>
  <dc:creator>` + creator + `</dc:creator>
  <category><![CDATA[` + category + `]]></category>
  <description><![CDATA[` + description + `]]></description>
</item>`
}

func newTestClient(ts *httptest.Server) *fastai.Client {
	cfg := fastai.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return fastai.NewClient(cfg)
}

func TestLatestParsesTitle(t *testing.T) {
	xml := rssXML(singleItem(
		"Practical Deep Learning for Coders",
		"https://www.fast.ai/posts/2024-01-01-course/",
		"Mon, 01 Jan 2024 12:00:00 GMT",
		"Jeremy Howard",
		"education",
		"<p>A summary about deep learning.</p>",
	))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("got %d posts, want 1", len(posts))
	}
	if posts[0].Title != "Practical Deep Learning for Coders" {
		t.Errorf("Title = %q", posts[0].Title)
	}
}

func TestLatestParsesAuthor(t *testing.T) {
	xml := rssXML(singleItem(
		"A Post",
		"https://www.fast.ai/posts/post/",
		"Mon, 01 Jan 2024 12:00:00 GMT",
		"Rachel Thomas",
		"education",
		"<p>Content here.</p>",
	))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if posts[0].Author != "Rachel Thomas" {
		t.Errorf("Author = %q, want %q", posts[0].Author, "Rachel Thomas")
	}
}

func TestLatestParsesURL(t *testing.T) {
	wantURL := "https://www.fast.ai/posts/2024-01-01-course/"
	xml := rssXML(singleItem(
		"Course Post",
		wantURL,
		"Mon, 01 Jan 2024 12:00:00 GMT",
		"Jeremy Howard",
		"technical",
		"<p>Summary here.</p>",
	))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if posts[0].URL != wantURL {
		t.Errorf("URL = %q, want %q", posts[0].URL, wantURL)
	}
}

func TestLatestParsesDate(t *testing.T) {
	xml := rssXML(singleItem(
		"Dated Post",
		"https://www.fast.ai/posts/dated/",
		"Thu, 07 Mar 2024 18:00:00 GMT",
		"Jeremy Howard",
		"",
		"<p>Details.</p>",
	))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if posts[0].Published != "2024-03-07" {
		t.Errorf("Published = %q, want %q", posts[0].Published, "2024-03-07")
	}
}

func TestLatestStripsSummaryHTML(t *testing.T) {
	xml := rssXML(singleItem(
		"HTML Stripping",
		"https://www.fast.ai/posts/html/",
		"Sat, 20 Jan 2024 10:00:00 +0000",
		"Jeremy Howard",
		"",
		"<p>This is the <b>summary</b> text.</p>",
	))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(posts[0].Summary, "<") || strings.Contains(posts[0].Summary, ">") {
		t.Errorf("Summary contains HTML tags: %q", posts[0].Summary)
	}
	if !strings.Contains(posts[0].Summary, "summary") {
		t.Errorf("Summary text missing: %q", posts[0].Summary)
	}
}

func TestLatestTruncatesSummary(t *testing.T) {
	long := strings.Repeat("x", 300)
	xml := rssXML(singleItem(
		"Long Post",
		"https://www.fast.ai/posts/long/",
		"Mon, 01 Jan 2024 00:00:00 +0000",
		"Jeremy Howard",
		"",
		"<p>"+long+"</p>",
	))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	runes := []rune(posts[0].Summary)
	if len(runes) > 150 {
		t.Errorf("Summary too long: %d runes", len(runes))
	}
}

func TestLatestRankOrder(t *testing.T) {
	items := singleItem("A", "https://www.fast.ai/a/", "Mon, 01 Jan 2024 00:00:00 +0000", "Author", "", "") +
		singleItem("B", "https://www.fast.ai/b/", "Tue, 02 Jan 2024 00:00:00 +0000", "Author", "", "") +
		singleItem("C", "https://www.fast.ai/c/", "Wed, 03 Jan 2024 00:00:00 +0000", "Author", "", "")
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 3 {
		t.Fatalf("got %d posts, want 3", len(posts))
	}
	for i, p := range posts {
		if p.Rank != i+1 {
			t.Errorf("posts[%d].Rank = %d, want %d", i, p.Rank, i+1)
		}
	}
}

func TestLatestLimit(t *testing.T) {
	items := ""
	for i := 0; i < 5; i++ {
		items += singleItem("T", "https://www.fast.ai/t/", "Mon, 01 Jan 2024 00:00:00 +0000", "Author", "", "")
	}
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Latest(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 {
		t.Errorf("got %d posts with limit=2, want 2", len(posts))
	}
}

func TestSearchFiltersByTitle(t *testing.T) {
	items := singleItem("Deep Learning Tips", "https://www.fast.ai/dl/", "Mon, 01 Jan 2024 00:00:00 +0000", "Jeremy Howard", "", "All about neural nets.") +
		singleItem("Coffee and Notebooks", "https://www.fast.ai/coffee/", "Tue, 02 Jan 2024 00:00:00 +0000", "Rachel Thomas", "", "A lifestyle post.")
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Search(context.Background(), "deep learning", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("got %d posts, want 1", len(posts))
	}
	if posts[0].Title != "Deep Learning Tips" {
		t.Errorf("Title = %q", posts[0].Title)
	}
}

func TestSearchFiltersBySummary(t *testing.T) {
	items := singleItem("Random Post", "https://www.fast.ai/rand/", "Mon, 01 Jan 2024 00:00:00 +0000", "Author", "", "This talks about transformers.") +
		singleItem("Another Post", "https://www.fast.ai/other/", "Tue, 02 Jan 2024 00:00:00 +0000", "Author", "", "Nothing relevant here.")
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Search(context.Background(), "transformers", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("got %d posts, want 1", len(posts))
	}
}

func TestSearchReturnsEmpty(t *testing.T) {
	items := singleItem("Neural Nets", "https://www.fast.ai/nets/", "Mon, 01 Jan 2024 00:00:00 +0000", "Author", "", "Code is great.")
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Search(context.Background(), "zyxwvutsrq", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 0 {
		t.Errorf("got %d posts, want 0", len(posts))
	}
}

func TestSearchFiltersByAuthor(t *testing.T) {
	items := singleItem("AI Ethics", "https://www.fast.ai/ethics/", "Mon, 01 Jan 2024 00:00:00 +0000", "Rachel Thomas", "education", "Important topic.") +
		singleItem("Model Training", "https://www.fast.ai/train/", "Tue, 02 Jan 2024 00:00:00 +0000", "Jeremy Howard", "technical", "Training details.")
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	posts, err := newTestClient(ts).Search(context.Background(), "rachel", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("got %d posts, want 1", len(posts))
	}
	if posts[0].Author != "Rachel Thomas" {
		t.Errorf("Author = %q", posts[0].Author)
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	items := singleItem("Retry Test", "https://www.fast.ai/retry/", "Mon, 01 Jan 2024 00:00:00 +0000", "Author", "", "")
	xml := rssXML(items)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(xml))
	}))
	defer ts.Close()

	cfg := fastai.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := fastai.NewClient(cfg)

	start := time.Now()
	_, err := c.Latest(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestGetUserAgent(t *testing.T) {
	var gotUA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(rssXML("")))
	}))
	defer ts.Close()

	cfg := fastai.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	c := fastai.NewClient(cfg)
	_, _ = c.Latest(context.Background(), 0)

	if gotUA == "" {
		t.Error("request carried no User-Agent")
	}
}
