# taumatix.github.io

Source of [taumatix.dev](https://taumatix.dev): the project index (libraries and tools), upstream pins and engineering notes.
Plain HTML and CSS with no build step. A push to `main` runs the checks, then the `deploy` job in
`.github/workflows/check.yml` publishes `index.html`, `404.html`, `CNAME`, `assets/` and `notes/` through
GitHub Pages (source: GitHub Actions). `tools/` is never served.

- `index.html`, `notes/`: pages. Each carries its own header and footer.
- `assets/`: stylesheet, theme and version-badge script, favicon, `og.png`.
- `tools/og.html`: source of `assets/og.png`. Regenerate it with headless Chrome at 1200x630.
- `tools/check_site.py`: the CI check, tested by `tools/test_check_site.py`. See "Keeping it current".

Preview: `python3 -m http.server --directory .`, then open `http://127.0.0.1:8000/`. Add `?theme=dark` to
check dark mode.

The project list is written by hand, so adding or releasing a library or tool means editing `index.html`.
Cards are grouped by maturity (Stable, Beta, Experimental), and the kind tag says library, server or CLI. A Go
library links its GoDoc, and a project whose GitHub homepage is its own website links that too. A
badge with `data-version` refreshes from the latest stable release in the browser. A card for a newer
pre-release omits it and names that version in its install command.

Licensed under Apache-2.0.

## Keeping it current

`python3 tools/check_site.py` compares `index.html` with the org's public repositories, on every PR and in a
weekly run. It fails on a missing card or pin-table row, a badge or install command behind the newest release,
a status that contradicts the version (Stable before 1.0, Beta after it), a card outside its status's group,
a missing GoDoc or website link, a wrong licence, a wrong count, or an API it could not reach. It learns of a
website from the repository's homepage field, so set that field. So a new release turns the check red until the page is updated.

It cannot check prose: card descriptions, status reasons and what each pin-table row names. Compare those
with the project's README and `UPSTREAM.md` when the project changes.

Difficulties and findings from building the projects become a post under `notes/`.
