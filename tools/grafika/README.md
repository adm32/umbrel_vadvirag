# Graphics tools (Facebook images, posters, profile pictures)

Python + Playwright (Chromium) scripts that build Vadvirág's social images from HTML/SVG, so the
text is always crisp and spelled exactly. Needs `pip install playwright pillow numpy opencv-python`
and `playwright install chromium`. Every script works from its own folder; outputs are gitignored.

| Folder | Makes | Run |
|---|---|---|
| `heti-menu/` | Weekly menu image for Facebook, Hungarian + German, 2160×2700 (4:5), on a watercolor background (`hatter.webp`, made with Gemini) | `python3 tools/heti.py --kepek [2026-12-21]` (the week's `from` date; default: last week in the file) → `kesz/*.jpg` and `*.txt` |
| `disco-plakat/` | Disco star-guest posters: portrait 1080×1350 (website + Facebook post) and landscape 1920×1005 (Facebook event cover) | `sh fetch_fonts.sh` once, then `python3 bg.py && python3 seq.py && python3 make.py && python3 grade.py` → `final-*.png` |
| `szilveszter-tal/` | New Year’s Eve cold platters poster, 2160×2700 (4:5): the plate is a clock (stuffed eggs as numbers, fork and knife at five to midnight). Texts and prices come from `holiday` in `ajanlatok.json` | `python3 make.py` → `kesz/*.jpg`; `--web` also makes the website’s plate image |
| `profilkep/` | Round-safe 1080×1080 profile pictures with the Vadvirág Disco logo: `lila.py` (purple, the one chosen for the "Vadvirág Rendezvények" page), `piros.py` (red-gold, with and without "RENDEZVÉNYEK") | `python3 lila.py` |
| `archiv/` | Older one-off scripts kept for reference (Facebook cover, narrated Disco TikTok video, advent TikTok story, earlier weekly-menu designs). Their inputs (videos, audio, Gemini pictures) are not in the repo and their paths point to the old session's `/tmp`. | read, adapt |

## Weekly menu (`heti-menu/make.py`)

- Data comes from the week in `ajanlatok.json` (or the archive). Per-week texts are optional: `fb` in the week (subtitle and
  the four lines of the green card) and `de_s` on a dish (shorter German name). `tools/heti.py` writes both.
- Between late November and Christmas it uses the advent-wreath background, otherwise `hatter-alap.webp` with the logo.
  Weeks of 4–5 days get a slim price bar, so the dishes stay readable.
- It also writes the post text next to each image (`kesz/*.txt`), with the measurable `/heti` link.
- Layout: one card per day with a big red date "door" (advent-calendar look), a price card and a
  green note card, free-delivery line and phone + website at the bottom. A fit loop shrinks the
  text (`--k`) until everything fits; it prints the dish font size (aim for ≥ 50 px on 3-day weeks, ≥ 40 px on 5-day weeks).
- The free-delivery window printed is 9:00–11:00 (matches the website since 2026-12-22).

## Disco posters (`disco-plakat/`)

- `make.py` holds one template and the four variants in `V` (`rony-allo`, `rony-fekvo`,
  `mr-rick-allo`, `mr-rick-fekvo`). Shared parts: logo, "SZTÁRVENDÉG", chrome name, script line,
  gold date pill (calendar + pin icons), contact line with icons.
- Two looks: **Rony** = red-gold Christmas (Montserrat 900 chrome, Great Vibes script, disco ball +
  fir branch with baubles cut from mom's Gemini poster); **Mr. Rick** = his own purple sequin look
  (Anton chrome, Lora gold "BÚÉK 2027", poppies from his old poster, gold ribbons, confetti,
  purple-tinted disco ball). Keep each star's own style; keep the info parts identical.
- `bg.py` (red bokeh) and `seq.py` (purple sequins) generate the backgrounds; `deco.py` draws
  fireworks, twisted ribbons, confetti and sparkles in SVG; `grade.py` is the final pass (soft
  bloom, split-tone grade, canvas texture, film grain), which Ádám asked for so nothing looks "raw".
- `assets/`: cut-outs with soft edges (`rony.webp` from the original photo with the human-segmentation
  model, `mr-rick.webp` keyed from green screen), `ball.webp`, `tree.webp`, `pipacs-*.webp`.
  Edges must fade gently; Ádám rejects hard cut-out edges.
- Website copies: portrait → `src/weboldal/site/img/disco/<name>-N-nagy.webp` (1080×1350) and
  `<name>-N.webp` (720×900). Raise N for every new version (images are cached 30 days) and update
  `ajanlatok.json`.
