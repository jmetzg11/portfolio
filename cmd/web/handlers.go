package main

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"

	"portfolio.jmetzg11/internal/content"
	"portfolio.jmetzg11/internal/news"
)

func ping(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	data := templateData{
		IsHome:     true,
		Projects:   content.Projects,
		GithubIcon: content.GithubIconPath,
	}
	app.render(w, r, http.StatusOK, "home.html", data)
}

func (app *application) news(w http.ResponseWriter, r *http.Request) {
	data := templateData{
		NewsCategories: news.Categories,
	}
	app.render(w, r, http.StatusOK, "news.html", data)
}

func (app *application) newsFeed(w http.ResponseWriter, r *http.Request) {
	feed, ok := news.FeedByID(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}

	items, err := app.newsClient.Items(feed)
	if err != nil {
		app.logger.Warn("news feed failed", "feed", feed.ID, "err", err)
		http.Error(w, "couldn't load this feed", http.StatusBadGateway)
		return
	}

	cursor, _ := strconv.Atoi(r.URL.Query().Get("cursor"))
	page, next := news.Page(items, cursor, 3)

	data := templateData{
		NewsItems: page,
		NewsNext:  next,
	}
	app.renderTemplate(w, r, http.StatusOK, "news.html", "news_items", data)
}

func (app *application) investing(w http.ResponseWriter, r *http.Request) {
	summary, err := app.stocks.Summary()
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	display := summary.Display()

	data := templateData{
		Stocks: display.Stocks,
		Crypto: display.Crypto,
	}
	app.render(w, r, http.StatusOK, "investing.html", data)
}

func (app *application) bjj(w http.ResponseWriter, r *http.Request) {
	data := templateData{
		BJJTechniques: content.BJJTechniques,
	}
	app.render(w, r, http.StatusOK, "bjj.html", data)
}

func (app *application) geography(w http.ResponseWriter, r *http.Request) {
	encoded, err := json.Marshal(content.MarkersByYear)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	data := templateData{
		Years:   content.Years(),
		MapData: template.JS(encoded),
	}
	app.render(w, r, http.StatusOK, "geography.html", data)
}

func (app *application) cdmx(w http.ResponseWriter, r *http.Request) {
	lang := content.CDMXLang(r.URL.Query().Get("lang"))

	encoded, err := json.Marshal(content.CDMXMarkers(lang))
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	data := templateData{
		CDMXSections: content.CDMXSections(lang),
		CDMXToBook:   content.CDMXToBook(lang),
		CDMXText:     content.CDMXText(lang),
		Lang:         lang,
		MapData:      template.JS(encoded),
	}
	app.render(w, r, http.StatusOK, "cdmx.html", data)
}

func (app *application) purchases(w http.ResponseWriter, r *http.Request) {
	data := templateData{
		BackURL:   "/cdmx",
		BackLabel: "CDMX",
	}
	app.render(w, r, http.StatusOK, "purchases.html", data)
}

func (app *application) cdmxDetail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	lang := content.CDMXLang(r.URL.Query().Get("lang"))

	detail, ok := content.CDMXDetailBySlug(slug, lang)
	if !ok {
		http.NotFound(w, r)
		return
	}

	place, ok := content.CDMXPlaceBySlug(slug, lang)
	if !ok {
		http.NotFound(w, r)
		return
	}

	data := templateData{
		CDMXDetail: detail,
		CDMXPlace:  place,
		CDMXText:   content.CDMXText(lang),
		Lang:       lang,
		BackLabel:  "CDMX",
	}
	data.BackURL = "/cdmx" + data.LangQuery()

	app.render(w, r, http.StatusOK, "cdmx_detail.html", data)
}

func (app *application) farmsville(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, http.StatusOK, "farmsville.html", templateData{})
}

func (app *application) certificates(w http.ResponseWriter, r *http.Request) {
	data := templateData{
		Certificates: content.Certificates,
	}
	app.render(w, r, http.StatusOK, "certificates.html", data)
}
