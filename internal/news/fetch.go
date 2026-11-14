package news

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

type Item struct {
	Title   string `xml:"title"`
	Link    string `xml:"link"`
	PubDate string `xml:"pubDate"`
	// Dublin Core date, used instead of pubDate by some feeds (SPIP sites).
	DCDate string `xml:"http://purl.org/dc/elements/1.1/ date"`
}

func (i Item) Date() string {
	if t := i.time(); !t.IsZero() {
		return t.Format("Jan 2")
	}
	return ""
}

// time returns the zero time if neither date parses. RSS specifies RFC 822 for
// pubDate, but feeds disagree on the zone form.
func (i Item) time() time.Time {
	s := strings.TrimSpace(i.PubDate)
	for _, layout := range []string{time.RFC1123Z, time.RFC1123} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	if t, err := time.Parse(time.RFC3339, strings.TrimSpace(i.DCDate)); err == nil {
		return t
	}
	return time.Time{}
}

type rss struct {
	Items []Item `xml:"channel>item"`
}

var httpClient = &http.Client{Timeout: 5 * time.Second}

func Fetch(url string) ([]Item, error) {
	if strings.HasPrefix(url, telegramPrefix) {
		return fetchTelegram(url)
	}

	resp, err := get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var doc rss
	if err := xml.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return nil, err
	}

	// Newest first, because some feeds pin old posts to the top. Undated posts
	// have the zero time, so they sink to the bottom.
	slices.SortStableFunc(doc.Items, func(a, b Item) int {
		return b.time().Compare(a.time())
	})
	return doc.Items, nil
}

func get(url string) (*http.Response, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("%s returned %s", url, resp.Status)
	}
	return resp, nil
}
