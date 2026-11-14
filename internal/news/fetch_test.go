package news

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestFetch(t *testing.T) {
	items, err := Fetch("https://hnrss.org/newest?points=100")
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		t.Log(item.Title)
	}
}

func TestFetchAll(t *testing.T) {
	for _, c := range Categories {
		for _, f := range c.Feeds {
			t.Run(f.ID, func(t *testing.T) {
				items, err := Fetch(f.URL)
				if err != nil {
					t.Fatal(err)
				}
				if len(items) == 0 {
					t.Fatal("no items")
				}
				t.Logf("%d items, first: %s", len(items), items[0].Title)
			})
		}
	}
}

func TestClientCache(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Write([]byte(`<rss><channel><item><title>Hello</title></item></channel></rss>`))
	}))
	defer srv.Close()

	c := NewClient()
	feed := Feed{ID: "test", URL: srv.URL}

	for range 2 {
		items, err := c.Items(feed)
		if err != nil {
			t.Fatal(err)
		}
		if len(items) != 1 || items[0].Title != "Hello" {
			t.Fatalf("got %+v, want one item title Hello", items)
		}
	}

	if got := hits.Load(); got != 1 {
		t.Fatalf("server hit %d times, want 1", got)
	}
}
