package news

import (
	"sync"
	"time"
)

type entry struct {
	items   []Item
	fetched time.Time
}

type Client struct {
	ttl   time.Duration
	mu    sync.Mutex
	cache map[string]entry
}

func NewClient() *Client {
	return &Client{
		ttl:   10 * time.Minute,
		cache: map[string]entry{},
	}
}

func (c *Client) Items(feed Feed) ([]Item, error) {
	c.mu.Lock()
	e, ok := c.cache[feed.ID]
	c.mu.Unlock()

	if ok && time.Since(e.fetched) < c.ttl {
		return e.items, nil
	}

	items, err := Fetch(feed.URL)
	if err != nil {
		if ok {
			return e.items, nil
		}
		return nil, err
	}

	c.mu.Lock()
	c.cache[feed.ID] = entry{items: items, fetched: time.Now()}
	c.mu.Unlock()
	return items, nil
}
