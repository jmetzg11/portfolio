package news

import "testing"

const telegramPage = `
<div class="tgme_widget_message_wrap js-widget_message_wrap"><div class="tgme_widget_message" data-post="chan/1">
<div class="tgme_widget_message_text js-message_text" dir="auto"><b>Older post<br/></b><br/>body</div>
<time datetime="2026-11-13T10:00:00+00:00" class="time">10:00</time></div></div>
<div class="tgme_widget_message_wrap js-widget_message_wrap"><div class="tgme_widget_message" data-post="chan/2">
<div class="tgme_widget_message_photo_wrap"></div>
<time datetime="2026-11-13T11:00:00+00:00" class="time">11:00</time></div></div>
<div class="tgme_widget_message_wrap js-widget_message_wrap"><div class="tgme_widget_message" data-post="chan/3">
<div class="tgme_widget_message_text js-message_reply_text" dir="auto">Quoted reply</div>
<div class="tgme_widget_message_text js-message_text" dir="auto">Newer &amp; <a href="x">linked</a></div>
<time datetime="2026-11-14T12:00:00+00:00" class="time">12:00</time></div></div>
`

func TestParseTelegram(t *testing.T) {
	items := parseTelegram(telegramPage)

	want := []Item{
		{Title: "Newer & linked", Link: "https://t.me/chan/3", PubDate: "Sat, 14 Nov 2026 12:00:00 +0000"},
		{Title: "Older post", Link: "https://t.me/chan/1", PubDate: "Fri, 13 Nov 2026 10:00:00 +0000"},
	}
	if len(items) != len(want) {
		t.Fatalf("got %d items, want %d: %+v", len(items), len(want), items)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Errorf("item %d = %+v, want %+v", i, items[i], want[i])
		}
	}
}
