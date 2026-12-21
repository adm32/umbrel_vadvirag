# Notes for Claude

Read `README.md` first. Its "Common jobs" table says which file to edit for menus, offers,
prices and fees, and "Where to look" maps every source file. Search `src/` before writing a
new function, because most helpers already exist.

- `vadvirag-*/` is what Umbrel installs (yml, compose, prebuilt `bin/`). `src/<app>/` is the Go
  source. Build with `sh src/<app>/build.sh` and never edit `bin/`.
- Release with `./release.sh <app> <version> "<one-line Hungarian note>"`; it does the version bump, the
  note, the build, the checks, the commit and the push. Run `git pull --rebase` before you start, because
  other sessions push here too.
- A change to `src/rendelesek/menu.json` or `fees.go` needs a website build as well, because
  `src/weboldal/menu-fallback.json` is generated from them.
- Weekly menu: use `python3 tools/heti.py` (see its header), don't type the JSON by hand. It fills in known
  translations and makes the Facebook images and post texts.
- Before a UI release run `sh tools/dev/elonezet.sh` and look at the screenshots. It also fails on browser errors.
- Don't add external libraries, fonts or scripts, and keep comments in served files short,
  because speed matters.
- Facebook images (weekly menu HU/DE through `tools/heti.py --kepek`, Disco posters, profile pictures) are made with the scripts in
  `tools/grafika/` (see its README). Keep their output out of git.
