## Sections

The home page lists these, in this order, from `internal/content/home.go`.

| Project | What it is | Lives in |
|---|---|---|
| News | RSS feeds by language, loaded when a card opens | `/news`, `internal/news/` |
| See My Family | Track and visualize family relations across the globe and time | external: seemyfamily.net |
| American Empire | Documents various international interventions | external: american-empire.fly.dev |
| Automated investing | Live stock + crypto holdings | `/investing`, `internal/stocks/` |
| CDMX | Map and guide of Mexico City, EN/RU | `/cdmx`, `internal/content/cdmx.go` |
| Farmsville | Helps a community farm share its harvest | `/farmsville` |
| Geography | Places I have visited, by year | `/geography`, `internal/content/geography*.go` |
| Government Spending | Government spending by agency and geography | external: gov-spending.fly.dev |
| Helen's Books | Under construction | external: helenmetzgerbook.com |
| BJJ Reference | My favorite techniques | `/bjj`, `internal/content/bjj.go` |
| Education & Certificates | Diplomas and certificates | `/certificates`, `internal/content/certificates.go` |



## Running locally

- `make run`: loads `.env` and starts `air`, a live-reloading server on http://localhost:4000
- `make down`: kills a stray server still holding port 4000

