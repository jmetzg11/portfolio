package news

import (
	"errors"
	"html"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Public Telegram channels have a web preview at t.me/s/<channel>. It isn't a
// feed, so this scrapes its HTML; expect it to need fixing if Telegram changes
// the page.
const telegramPrefix = "https://t.me/s/"

var (
	tgPost = regexp.MustCompile(`data-post="([^"]+)"`)
	// js-message_text, not js-message_reply_text, which is a quoted reply.
	tgText = regexp.MustCompile(`(?s)class="tgme_widget_message_text js-message_text"[^>]*>(.*?)</div>`)
	tgDate = regexp.MustCompile(`<time datetime="([^"]+)"`)
	tgBR   = regexp.MustCompile(`<br\s*/?>`)
	tgTag  = regexp.MustCompile(`<[^>]+>`)
)

func fetchTelegram(url string) ([]Item, error) {
	resp, err := get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	items := parseTelegram(string(body))
	if len(items) == 0 {
		return nil, errors.New(url + ": no posts (is the channel's web preview off?)")
	}
	return items, nil
}

func parseTelegram(page string) []Item {
	var items []Item
	for _, msg := range strings.Split(page, `class="tgme_widget_message_wrap`)[1:] {
		post := tgPost.FindStringSubmatch(msg)
		text := tgText.FindStringSubmatch(msg)
		if post == nil || text == nil {
			continue
		}
		title := telegramTitle(text[1])
		if title == "" {
			continue
		}

		item := Item{Title: title, Link: "https://t.me/" + post[1]}
		if dates := tgDate.FindAllStringSubmatch(msg, -1); dates != nil {
			if t, err := time.Parse(time.RFC3339, dates[len(dates)-1][1]); err == nil {
				item.PubDate = t.Format(time.RFC1123Z)
			}
		}
		items = append(items, item)
	}
	// The page lists oldest first; feeds are newest first.
	slices.Reverse(items)
	return items
}

// telegramTitle uses a post's first non-empty line, since posts have no title.
func telegramTitle(raw string) string {
	for _, line := range tgBR.Split(raw, -1) {
		line = strings.Join(strings.Fields(html.UnescapeString(tgTag.ReplaceAllString(line, ""))), " ")
		if line == "" {
			continue
		}
		if r := []rune(line); len(r) > 140 {
			line = string(r[:140]) + "…"
		}
		return line
	}
	return ""
}
