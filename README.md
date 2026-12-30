# Vadvirág Étterem – Umbrel apps

An Umbrel community app store (store id `vadvirag`) with three apps for Vadvirág Étterem
(Zalaudvarnok, vadviragetterem.com). All three are small Go programs. Umbrel installs the
`vadvirag-*` folders, and the source code is in `src/`.

```
vadvirag-weboldal/        the website, vadviragetterem.com (port 4748)       ← built from src/weboldal
vadvirag-rendelesek/      Rendelések: online orders + the kitchen's app (4747) ← built from src/rendelesek
vadvirag-iranyitopult/    Irányítópult: monitoring, statistics, ntfy (4749)  ← built from src/iranyitopult
src/                      Go source, one folder per program; src/kozos is shared by the two staff apps
tools/szallitasi_dij.py   delivery-fee calculator (OpenStreetMap distances → fee table), runs on a Mac
tools/grafika/            Facebook images: weekly menu, Disco posters, profile pictures (see its README)
tools/heti.py             weekly menu: text → ajanlatok.json, Facebook images and post texts
tools/dev/                local testing: `sh tools/dev/elonezet.sh` runs all three apps and takes screenshots (`NAP=…  PERC=600` = as if it were that day, 10:00); also a mock Rendelések and a screenshot helper
docs/advent.md            how to run the advent calendar again
check.sh                  builds and tests everything without touching bin/
release.sh                one-step release: version, note, build, check, commit, push
```

How the three fit together:

- The **website** serves `src/weboldal/site/`. It asks Rendelések for the live menu. If Rendelések
  can't be reached, it shows `menu-fallback.json`, which is built into the program. It also proxies
  `/rendeles` (the order page) to Rendelések, so guests stay on vadviragetterem.com.
- **Rendelések** prices every order from its own `menu.json`, shows orders in the kitchen's app,
  and sends web push and ntfy notifications and e-mails.
- The **Irányítópult** reads both over internal ports (website :9090, Rendelések :9091). These
  ports are never published.

## Common jobs

| Job | Edit | Then |
|---|---|---|
| **Weekly menu** | Write the week in Hungarian into a text file (format: top of `tools/heti.py`), run `python3 tools/heti.py het.txt`. Dishes served before get their English and German from `tools/heti-archiv.json`; for new ones it prints the lines to fill in. Finished weeks move to the archive by themselves. Then `python3 tools/heti.py --kepek` makes both Facebook images and the post texts | website release |
| Weekend offer, events (bál), holiday offer (karácsony, phone orders only) | `src/weboldal/ajanlatok.json` (live data checked by `ajanlat_elo_test.go`; rules tested on the frozen `testdata/ajanlatok-2026.json`). A weekend offer also needs its price in `weekendPrices` (`src/rendelesek/pricing.go`). For a new event, copy an entry from `src/weboldal/testdata/esemenyek-pelda.json` (the past ball and Mikulás) into `"events"` | website release |
| Menu items, prices, sizes | `src/rendelesek/menu.json` (translations: `src/weboldal/site/data/menu-i18n.json`) | Rendelések **and** website release (the website's fallback menu is built from it) |
| Drinks list | `src/weboldal/site/data/drinks.json` | website release |
| Delivery fees per village | `defaultFees()` in `src/rendelesek/fees.go` (calculator: `tools/szallitasi_dij.py`) | Rendelések + website release |
| Weekly promotion (gift drink) | `src/rendelesek/akcio.json` | Rendelések release |
| Pre-order offer (e.g. Márton-nap) | `src/rendelesek/elorendeles.json` | Rendelések release |
| Giveaway | `src/rendelesek/nyeremenyjatek.json` | Rendelések release |
| Advent calendar (days, gifts, rules, draw) | `src/rendelesek/advent.json` (`show_from`/`show_until` turn it on and off; `art` = the drawing behind the door; tests: `advent_test.go`) | Rendelések release |
| New Year’s Eve platters page | same `holiday` block with `"kind": "newyear"`: page `/szilveszter` (`pg-xm pg-ny`, `NYPAGE`), one price per platter (`p1` + `serves`), `sides`, `extra`, `tag`, `sum`; the plate-clock is `site/img/szilveszter-tanyer.webp` (made by `tools/grafika/szilveszter-tal/make.py --web`) | weboldal release |
| Christmas platters page | `/karacsony` is `index.html` with `class="pg-xm"` on `<html>` (made in `main.go`, `xmPage`); `site/app.js` shows only `#karacsony` there (`XMPAGE`), the main page only shows the hero button. Content: `holiday` in `ajanlatok.json` | weboldal release |
| Advent calendar look (board picture, door drawings, door positions) | `src/weboldal/site/img/advent/` (`tabla.webp` 16:9 for computers, `tabla-m.webp` 3:4 for phones, one `<art>.webp` per door with a transparent background; made with Nano Banana) and `ADV_LAY` in `site/app.js` (door rectangles in picture units; `h` is the house door for the draw day). A new board picture must keep the same aspect ratio, and the doors must be moved to match it. Before the first door day the site shows only a "coming soon" card with a countdown (`advTease` in `site/app.js`). Once the draw has closed (`draw_closed` from Rendelések) the calendar and its hero item disappear from the website; codes keep working by e-mail and in the kitchen app. Next year: `docs/advent.md` | weboldal release |
| Facebook giveaway with a fixed list of names | `src/rendelesek/facebook_jatek.json` (empty `id` turns it off) | Rendelések release |
| Dish photos | Square photo → `src/weboldal/site/img/etel/<slug>.webp` (800 px) and `<slug>-s.webp` (320 px), then `"img": "<slug>"` on the item in `src/rendelesek/menu.json` (several items may share one photo). `etelfoto_test.go` checks that every photo is used and exists in both sizes | Rendelések + website release |
| Website texts (HU/DE/EN) | `src/weboldal/site/i18n.js` and `index.html` (`data-t="key"`) | website release |
| Bar page for parties (`/pult`): built-in drinks and prices (from Servitor, Dec 2026; not the website's `drinks.json`) | the `BASE` list in `src/rendelesek/web/pult.html` (staff can add, change and hide drinks on the page itself; those are kept in `data/pult.json`). Order of drinks (drag or sort in edit mode) and the daily close per bar (`zarasok`, deletes nothing, can be reopened) are shared between the computers. It keeps working without a connection and is not a cash register: the slip says "NEM ADÓÜGYI BIZONYLAT", keep that | orders release |
| Disco parties (star guest, date, posters, Facebook event) | `disco` in `src/weboldal/ajanlatok.json`: each party has `poster` (720×900), `poster_full` (1080×1350) and `event` (Facebook event URL, the Info button opens it; without it the button calls the restaurant). `open_from`/`open_to` (default 20:00–03:00) say when the party runs: in that window the site shows "Most buli van, hajnali 3-ig nyitva!" instead of the normal hours and the order buttons lead to the party (`partyAt` in `ajanlat.go`, `partyState` in `app.js`; `events` work the same with `time`/`open_to`). A party disappears when it ends. The main page shows them in the "Közelgő" card (`#dcTease`, `renderTease`) together with the coming `events`, by date. Posters are made with `tools/grafika/disco-plakat/` | website release |
| Short, measurable links for posters and posts (`/heti`, `/ebed`, `/rendelj`…) | `src/weboldal/rovidlinkek.json`; visitors show up under Látogatók → Kampánylinkek in the Irányítópult | website release |

**Release** = `./release.sh <app> <version> "<Hungarian note>"` (`+` as the version = next patch number; several
apps in one go: repeat the three arguments). It pulls, raises the version in both places, adds the note, builds,
runs `./check.sh`, refuses personal-data files, commits and pushes. `PUSH=0 ./release.sh …` stops before the push.
Then press Update on both Umbrels.

| App | Version lives in |
|---|---|
| website | `vadvirag-weboldal/umbrel-app.yml` + `const version` in `src/weboldal/main.go` |
| Rendelések | `vadvirag-rendelesek/umbrel-app.yml` + `const appVersion` in `src/rendelesek/settings.go` |
| Irányítópult | `vadvirag-iranyitopult/umbrel-app.yml` + `const version` in `src/iranyitopult/main.go` |

## Where to look

### Website – `src/weboldal`

| File | What it does |
|---|---|
| `main.go` | Server, live menu from Rendelések, the `/rendeles` proxy, caching, security headers |
| `ajanlat.go` + `ajanlatok.json` | Weekly menu, weekend offer, events. What shows is decided by the Budapest date. A week may have `"img"` (e.g. `heti-karacsony`): a decoration strip on the weekly card from `site/img/<img>.webp` (1600×300) and `<img>-m.webp` (800×300, phones), with the title on it. |
| `schedule.go` | Automatic changes (seasonal theme, offers) and their manual overrides |
| `stats.go` | Visitor statistics without cookies, and the internal :9090 port for the Irányítópult |
| `cleanup.go` | Cleaning the statistics (bots, own devices) |
| `links.go` + `rovidlinkek.json` | Short links that carry a campaign name |
| `menu-fallback.json` | **Generated** by `build.sh` from `../rendelesek/menu.json`. Don't edit it. |
| `site/index.html` | The page: hero, offers, menu, events, gallery, delivery, contact. `/karacsony` and `/disco` are the same page with `pg-xm` / `pg-dc` on `<html>` (`subPages` in `main.go`), showing only that block. The hero's current offers sit in one light list (`#heroList`); `tidyHero` in `app.js` shows all of them, live ones first by date, "coming soon" ones last |
| `site/app.js` | Everything interactive. Sections are marked `/* ---- name */`: nyelv, fejléc, nyitvatartás, étlap, ajánlatok (advent calendar, giveaway, events, weekly promotion, pre-order, daily offer, new burgers), allergének, „Mit egyek ma?”, kiszállítás, galéria, üzenet/foglalás, évszakok (falling decorations, fireworks, Christmas lights). |
| `site/i18n.js` | All UI texts in three languages |
| `site/style.css` | All styles (fonts first, then the page in order) |
| `site/data/` | Menu translations and the drinks list |

### Rendelések – `src/rendelesek`

| File | What it does |
|---|---|
| `main.go` | `main()`: loads settings and orders, starts the servers and background jobs |
| `config.go` | `config.json`: the settings structure and defaults |
| `store.go` | `orders.json`: the Order type and storage |
| `app.go` | The running app and taking in a new order |
| `public.go` + `web/rendeles.html` | The guest's order page `/rendeles` and its API (menu, cart, live status) |
| `pricing.go`, `packaging.go`, `fees.go` | Order price (free text and daily/weekend offers too, old prices by date), take-away boxes (32 cm pizza 250 Ft since 2026-12-18; sauce pot 100 Ft for the sauce section, Extra szósz except tube ketchup/mayo, and dishes with `"sauce_box": true` in menu.json), delivery fees and travel times. Real orders as tests: `pricing_real_test.go` |
| `akcio.go`, `preorder.go`, `giveaway.go`, `raffle.go` | Weekly promotion, pre-orders, giveaway, raffle |
| `advent.go` + `advent.json` | Advent calendar: one door a day per phone number, the gift is added to online orders with that number by itself (`adventClaim` reserves it in one step), dine-in guests show a code/QR that staff check under "Advent" in the kitchen app; code e-mail with QR, the draw. `adventNow` can be moved with the `ADVENT_NOW` env var for local testing only. Staff can practise with the code `PROBA` (nothing is saved). `adventSum` gives the numbers for the staff screen and `GET /dash/advent` (no personal data) for the Irányítópult. Preview: the Irányítópult gets a 3-hour key from `GET /dash/advent/preview` and embeds `/?elonezet=KEY&nap=DAY`; with a valid key the public advent endpoints answer as if it were that day and save nothing (the website then allows framing, skips tracking and the cookie banner). `qr.go` is a small QR encoder (no library) |
| `messages.go` | Table booking, event sign-ups (e.g. Mikulás), inquiries and questions from the website, and their e-mails ("megkaptuk" at once, confirmation on "Visszaigazolom") |
| `privacy.go` | Personal data: orders, messages, pre-orders and raffles lose it after 400 days, advent players 30 days after the prize expires. `alertItems` keeps names and free text out of ntfy alerts |
| `guard.go` | Flood protection: per-guest limits (phone, e-mail, browser, IP), blocking unwanted guests, ntfy alert |
| `http.go` + `web/index.html` | The kitchen's app: login, order list, accept/reject, API routes |
| `jelszo.go` | The staff password is stored as a salted hash; how to set a forgotten one |
| `settings.go` + `web/setup.html` | First setup, settings menu, backup and migration |
| `push.go`, `ntfy.go`, `mail.go` | Web push, ntfy and e-mail notifications |
| `dash.go` | Internal :9091 data for the Irányítópult |
| `cleanup.go`, `total.go` | Test-order filtering, setting an order's exact total |
| `fields.go`, `wix.go` | Old Wix-form orders (field recognition, polling and webhook) |
| `platform.go`, `restart_*.go`, `console_windows.go` | Runs both on Umbrel and as the old Windows program |

### Irányítópult – `src/iranyitopult`

| File | What it does |
|---|---|
| `main.go` | Version, `main()` |
| `config.go` | `settings.json` (ntfy topic, thresholds) |
| `fetch.go` | Reading data from the website and Rendelések |
| `monitor.go`, `checks.go` | Status, alerts and the checks that run every minute |
| `automation.go` | The "Automatikus" view and analysis export |
| `cleanup.go` | Marking test orders and own devices |
| `auth.go` + `authweb/` | Password lock; the login steps themselves are in `src/kozos` |
| `headers.go` | Security headers; only our own inline scripts may run (by hash, computed at start) |
| `http.go` + `web/index.html` | The dashboard (UI and its JavaScript are in `index.html`) |

## Rules

- Never commit anything from `data/` (orders, passwords, keys). The repo is public: no guest names either
  (`facebook_jatek.json` must be emptied after the draw).
- Daily offer: orderable 9:00–14:00, free delivery to three villages 9:00–11:00. The times are in `public.go`
  (`dailyFrom`…), `rendeles.html` (`dailyState`), `site/app.js` (`DAILY`) and `site/i18n.js`.
- Prices never come from the guest: the cart is priced from `menu.json`, and prices typed into a free-text order
  are ignored (`distrust` in `pricing.go`). A new weekend offer needs a line in `weekendPrices` too.
- Staff login (`src/kozos/belepes.go`, `Gate`): password, then a code from the phone (TOTP) if it is turned on under
  Beállítások. The code is only asked from the internet and once per device; the local network needs just the password,
  so nobody can be locked out for good. Wrong tries are counted per address, known devices have their own allowance,
  a new device or repeated wrong codes send an ntfy alert. Never trust a client address other than `CF-Connecting-IP`
  when that header is present.
- `security_test.go` in every app guards logins, hidden routes, headers and crafted orders. Keep it passing.
- No external scripts, fonts or trackers. Fonts and images are served by the website itself.
- UI work follows the 20 UX & animation principles (snappy, eased, big tap targets, few choices).
