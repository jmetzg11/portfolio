# portfolio

Personal site in Go: a `net/http` server with HTML templates. Templates, CSS, JS
and images are all embedded in the binary with `//go:embed`. Deployed on Fly.io.

## Sections

| Route | What it is | Content lives in |
|---|---|---|
| `/` | Home, with the project list | `internal/content/home.go` |
| `/investing` | Live stock + crypto holdings, pulled from an external API (cached 5 min) | `internal/stocks/` |
| `/bjj` | BJJ techniques with YouTube videos | `internal/content/bjj.go` |
| `/geography` | Map of where I've lived/travelled, by year | `internal/content/geography*.go`, `ui/static/js/geography.js` |
| `/certificates` | Certificates and diplomas | `internal/content/certificates.go` |
| `/farmsville` | Farmsville project page | `ui/html/pages/farmsville.html` |
| `/cdmx` | Mexico City guide, EN/RU (`?lang=ru`), with a map and a page per place at `/cdmx/{slug}` | `internal/content/cdmx.go`, `ui/static/js/cdmx.js` |
| `/cdmx/purchases` | CDMX purchases page | `ui/html/pages/purchases.html` |
| `/ping` | Health check | |

Most content is Go data in `internal/content/`. To add a place or technique,
edit the slice there. Nothing is looked up at runtime (coordinates are baked in).

## Layout

- `cmd/web/`: server: routes, handlers, template cache, middleware
- `internal/content/`: the site's data
- `internal/stocks/`: client for the investing API
- `ui/html/`: `base.html` plus one template per page
- `ui/static/`: CSS, JS and images (embedded via `ui/efs.go`)
- `assets/`: full-size source images (not served)
- `tools/genimages/`: downsizes `assets/` into `ui/static/img/`

## Running locally

Needs a `.env` (gitignored) with:

    STOCKS_API_URL=...

and an `.air.toml` (also gitignored) that builds `./cmd/web` into `./tmp/web`.

- `make run`: loads `.env` and starts `air`, a live-reloading server on http://localhost:4000
- `make down`: kills a stray server still holding port 4000

## Images

After adding or replacing anything in `assets/`, run:

    go run ./tools/genimages

This writes web-sized JPEGs into `ui/static/img/`, and those get committed.

## Deploying

    fly deploy

This builds the `Dockerfile` (a static binary on alpine) and listens on port 4000.
