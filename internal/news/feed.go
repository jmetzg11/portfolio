package news

type Feed struct {
	ID   string
	URL  string
	Name string
}

type Category struct {
	Language string
	Feeds    []Feed
}

var Categories = []Category{
	{
		Language: "Русский",
		Feeds: []Feed{
			{ID: "meduza", URL: "https://meduza.io/rss/all", Name: "Медуза"},
			{ID: "theinsider", URL: "https://theins.ru/feed", Name: "The Insider"},
			{ID: "mediazona", URL: "https://zona.media/rss", Name: "Медиазона"},
			{ID: "novaya_eu", URL: "https://novayagazeta.eu/feed/rss", Name: "Новая газета Европа"},
			{ID: "bbc_ru", URL: "https://feeds.bbci.co.uk/russian/rss.xml", Name: "Би-би-си"},
			{ID: "svoboda", URL: "https://www.svoboda.org/api/z-pqpil-vomx-tper-ipp", Name: "Радио Свобода"},
			{ID: "tg_echo", URL: "https://t.me/s/echoonline_news", Name: "Эхо / Новости"},
			{ID: "ru_global_affairs", URL: "https://globalaffairs.ru/feed/", Name: "Россия в глобальной политике"},
			{ID: "interfax", URL: "https://www.interfax.ru/rss", Name: "Интерфакс"},
			{ID: "rbc_news", URL: "https://rssexport.rbc.ru/rbcnews/news/30/full.rss", Name: "РБК"},
			{ID: "habr_top", URL: "https://habr.com/ru/rss/best/daily/?fl=ru", Name: "Хабр (лучшее за день)"},
			{ID: "forumdaily", URL: "https://www.forumdaily.com/feed/", Name: "ForumDaily"},
		},
	},
	{
		Language: "Español",
		Feeds: []Feed{
			{ID: "elpais_am", URL: "https://feeds.elpais.com/mrss-s/pages/ep/site/elpais.com/section/america/portada", Name: "El País América"},
			{ID: "elpais_us", URL: "https://feeds.elpais.com/mrss-s/pages/ep/site/elpais.com/section/us/portada", Name: "El País US"},
			{ID: "bbc_mundo", URL: "https://feeds.bbci.co.uk/mundo/rss.xml", Name: "BBC Mundo"},
			{ID: "ciper", URL: "https://www.ciperchile.cl/feed/", Name: "CIPER Chile"},
			{ID: "elfaro", URL: "https://elfaro.net/es/feed", Name: "El Faro"},
			{ID: "infobae", URL: "https://www.infobae.com/arc/outboundfeeds/rss/category/america/", Name: "Infobae América"},
			{ID: "seul_ar", URL: "https://seul.ar/feed/", Name: "Seúl"},
			{ID: "cronista", URL: "https://www.cronista.com/files/rss/news.xml", Name: "El Cronista"},
			{ID: "lanacion_eco", URL: "https://www.lanacion.com.ar/arc/outboundfeeds/rss/category/economia/", Name: "La Nación Economía"},
			{ID: "mondiplo_es", URL: "https://mondiplo.com/spip.php?page=backend", Name: "Le Monde diplomatique (España)"},
			{ID: "mondiplo_cl", URL: "https://www.lemondediplomatique.cl/spip.php?page=backend", Name: "Le Monde diplomatique (Chile)"},
			{ID: "eldiplo", URL: "https://www.eldiplo.info/feed/", Name: "Le Monde diplomatique (El Diplo)"},
			{ID: "laprensalatina", URL: "https://www.laprensalatina.com/feed/", Name: "La Prensa Latina"},
		},
	},
	{
		Language: "English",
		Feeds: []Feed{
			{ID: "hacker_news", URL: "https://hnrss.org/newest?points=100", Name: "Hacker News"},
			{ID: "ars_technica", URL: "https://feeds.arstechnica.com/arstechnica/index", Name: "Ars Technica"},
			{ID: "stratechery", URL: "https://stratechery.com/feed/", Name: "Stratechery"},
			{ID: "pragmatic_engineer", URL: "https://newsletter.pragmaticengineer.com/feed", Name: "The Pragmatic Engineer"},
			{ID: "lwn", URL: "https://lwn.net/headlines/rss", Name: "LWN.net"},
			{ID: "krebs", URL: "https://krebsonsecurity.com/feed/", Name: "Krebs on Security"},
			{ID: "facingsouth_politics", URL: "https://www.facingsouth.org/taxonomy/term/6/feed", Name: "Facing South: Politics"},
			{ID: "facingsouth_economy", URL: "https://www.facingsouth.org/taxonomy/term/3/feed", Name: "Facing South: Economy"},
			{ID: "hugging_face", URL: "https://huggingface.co/blog/feed.xml", Name: "Hugging Face Blog"},
		},
	},
}

func FeedByID(id string) (Feed, bool) {
	for _, c := range Categories {
		for _, f := range c.Feeds {
			if f.ID == id {
				return f, true
			}
		}
	}
	return Feed{}, false
}
