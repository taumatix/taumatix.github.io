#!/usr/bin/env python3
"""Checks the site: local links resolve, nothing private is named, and the landing page matches GitHub.

Reads the public GitHub API, with GITHUB_TOKEN if it is set. An API failure fails the check:
a comparison that did not run must not read as a page that is up to date.
"""
import json
import os
import pathlib
import re
import sys
import urllib.error
import urllib.request

ROOT = pathlib.Path(__file__).resolve().parent.parent
PRIVATE = ["agent-host", "agent-security-range", "taumatix/dev", "chat-archive", "chat-history"]
NOT_PROJECTS = {".github", "taumatix.github.io"}
LINK = re.compile(r'(?:href|src)="([^"#?]+)')
CARD = re.compile(r'<article class="card" data-repo="([^"]+)">(.*?)</article>', re.S)
VERSION = re.compile(r'<span class="version"( data-version)?>([^<]+)</span>')
SEMVER = re.compile(r"^v?(\d+)\.(\d+)\.(\d+)(?:-([0-9A-Za-z.-]+))?$")
CMD = re.compile(r'<div class="cmd mono">(.*?)</div>', re.S)
CMD_VERSION = re.compile(r'(?:@|from: ")v?(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)')
KIND = re.compile(r'<span class="tag kind(?: lib)?">([^<]+)</span>')
GROUP = re.compile(r'id="(stable|beta|experimental)"')


def semver_key(tag):
    """Sort key following semver precedence, or None for a tag that is not a version."""
    match = SEMVER.match(tag)
    if not match:
        return None
    pre = match.group(4)
    parts = tuple((0, int(p), "") if p.isdigit() else (1, 0, p) for p in pre.split(".")) if pre else ()
    return (int(match.group(1)), int(match.group(2)), int(match.group(3)), pre is None, parts)


def website_of(homepage):
    """A repository's homepage, when it is a website of its own rather than GoDoc or GitHub."""
    if not homepage or homepage.startswith(("https://pkg.go.dev/", "https://github.com/")):
        return None
    return homepage


def kind_of(body):
    match = KIND.search(body)
    return match.group(1) if match else ""


def check_links(name, body, repo):
    """A Go library links its GoDoc; a project with a website links that too."""
    errors = []
    links = re.findall(r'<a href="([^"]+)"', body)
    if '<span class="tag">Go</span>' in body and "library" in kind_of(body).lower():
        godoc = f"https://pkg.go.dev/github.com/taumatix/{name}"
        ours = [x for x in links if x == godoc or x.startswith((godoc + "/", godoc + "@"))]
        if not ours:
            errors.append(f"is a Go library: link its GoDoc, {godoc}")
        # Without a version, pkg.go.dev shows the latest stable release.
        elif repo["prerelease"] and not any(f"@{repo['tag']}" in x for x in ours):
            errors.append(f"GoDoc link must name {repo['tag']}")
    website = repo["website"]
    if website and website.rstrip("/") not in [x.rstrip("/") for x in links]:
        errors.append(f"link its website, {website}")
    return errors


def check_card(name, body, repo):
    """Errors in one project card, given what GitHub reports about its repository."""
    errors = check_links(name, body, repo)
    status = re.search(r'class="status status-(\w+)"', body)
    if not status:
        errors.append("has no status line")
    license_tags = re.findall(r'<span class="tag plain">([^<]+)</span>', body)
    # GitHub detects "GPL-2.0" for a project that is GPL-2.0-or-later.
    if repo["license"] not in [t.removesuffix("-or-later") for t in license_tags]:
        errors.append(f"license tags {license_tags} do not include {repo['license']}, which GitHub reports")

    tag = repo["tag"]
    if tag is None:
        errors.append("the repository has no release")
        return errors
    version = VERSION.search(body)
    if not version:
        errors.append("has no version badge")
        return errors
    refreshed, shown = bool(version.group(1)), version.group(2)
    if shown != tag:
        errors.append(f"shows {shown}, the newest release is {tag}")

    cmd = CMD.search(body)
    command = cmd.group(1) if cmd else ""
    named = CMD_VERSION.search(command)
    if named and named.group(1) != tag.lstrip("v"):
        errors.append(f"install command names {named.group(1)}, the newest release is {tag}")

    # site.js refreshes data-version badges from releases/latest, which skips pre-releases.
    if repo["prerelease"]:
        if refreshed:
            errors.append(f"drop data-version: the refresh would replace {tag} with the older stable release")
        if not named:
            errors.append(f"install command must name {tag}: @latest skips pre-releases")
    elif not refreshed:
        errors.append("add data-version so the badge follows new releases")

    major = semver_key(tag)[0]
    before_one = major == 0 or repo["prerelease"] and semver_key(tag)[:3] == (1, 0, 0)
    if status and status.group(1) == "stable" and before_one:
        errors.append(f"status stable needs 1.0 or later, the newest release is {tag}")
    if status and status.group(1) == "beta" and not before_one:
        errors.append(f"status beta means pre-1.0, the newest release is {tag}")
    return errors


def check_landing(html, repos):
    """Errors in the landing page. repos maps each public project to
    {"tag", "prerelease", "license", "upstream", "website"}."""
    errors = []
    cards = dict(CARD.findall(html))
    for name in sorted(set(repos) - set(cards)):
        errors.append(f"public repo {name!r} has no card")
    for name, body in cards.items():
        if name not in repos:
            errors.append(f"card {name!r} is not a public repository")
            continue
        errors += [f"card {name!r}: {e}" for e in check_card(name, body, repos[name])]

    # Cards are grouped by maturity: each sits under the heading its status names.
    groups = [(m.start(), m.group(1)) for m in GROUP.finditer(html)]
    for match in CARD.finditer(html):
        status = re.search(r'class="status status-(\w+)"', match.group(2))
        group = next((level for start, level in reversed(groups) if start < match.start()), None)
        if status and group != status.group(1):
            errors.append(f"card {match.group(1)!r} belongs in the {status.group(1)} group, not {group}")

    pins = re.search(r'<section id="pins">(.*?)</section>', html, re.S)
    rows = set(re.findall(r"<tr><td>([^<]+)</td>", pins.group(1))) if pins else set()
    for name in sorted(n for n in repos if repos[n]["upstream"] and n not in rows):
        errors.append(f"{name!r} has an UPSTREAM.md and no row in the pin table")

    total = len(cards)
    libraries = sum(kind_of(b) == "Library" for b in cards.values())
    tools = total - libraries
    languages = {lang: sum(f'<span class="tag">{lang}</span>' in b for b in cards.values())
                 for lang in ("Go", "Swift")}
    stats = {label: value for value, label in re.findall(r'<div class="stat"><b>([^<]+)</b><span>([^<]+)</span>', html)}
    want = {
        "libraries and tools": f"{libraries} + {tools}",
        "Go and Swift": f"{languages['Go']} + {languages['Swift']}",
        "declare an UPSTREAM.md": f"{sum(r['upstream'] for r in repos.values())} / {total}",
        "Apache-2.0 licensed": f"{sum(r['license'] == 'Apache-2.0' for r in repos.values())} / {total}",
    }
    for label, value in want.items():
        if stats.get(label) != value:
            errors.append(f"stat {label!r} reads {stats.get(label)!r}, want {value!r}")
    eyebrow = f"{libraries} libraries and {tools} tools"
    if eyebrow not in html:
        errors.append(f"headline count should read {eyebrow!r}")
    return errors


def check_websites(repos):
    """Every project has its own website. check_card makes the card link it."""
    return [f"{name!r}: the repository homepage must be https://{name}.taumatix.dev/"
            for name, repo in sorted(repos.items())
            if (repo["website"] or "").rstrip("/") != f"https://{name}.taumatix.dev"]


def check_pages():
    errors = []
    pages = [p for p in ROOT.rglob("*.html") if "tools" not in p.relative_to(ROOT).parts]
    for page in pages:
        text = page.read_text()
        rel = page.relative_to(ROOT)
        errors += [f"{rel}: names private repo {name!r}" for name in PRIVATE if name in text]
        for target in LINK.findall(text):
            if target.startswith(("http://", "https://", "mailto:")):
                continue
            path = ROOT / target.lstrip("/")
            if path.is_dir():
                path = path / "index.html"
            if not path.is_file():
                errors.append(f"{rel}: broken link {target}")
        errors += [f"{rel}: missing {tag}" for tag in ("<title>", 'name="viewport"', 'rel="icon"') if tag not in text]
    return len(pages), errors


def get(path, missing_ok=False):
    headers = {"Accept": "application/vnd.github+json"}
    if os.environ.get("GITHUB_TOKEN"):
        headers["Authorization"] = f"Bearer {os.environ['GITHUB_TOKEN']}"
    request = urllib.request.Request("https://api.github.com" + path, headers=headers)
    try:
        with urllib.request.urlopen(request, timeout=30) as response:
            return json.load(response)
    except urllib.error.HTTPError as exc:
        if missing_ok and exc.code == 404:
            return None
        raise


def public_projects():
    projects = {}
    for repo in get("/orgs/taumatix/repos?per_page=100&type=public"):
        name = repo["name"]
        # `private` is checked here too: a token that can see private repos must not list one.
        if repo["private"] or repo["archived"] or repo["fork"] or name in NOT_PROJECTS:
            continue
        releases = [r for r in get(f"/repos/taumatix/{name}/releases?per_page=100")
                    if not r["draft"] and semver_key(r["tag_name"])]
        newest = max(releases, key=lambda r: semver_key(r["tag_name"]), default=None)
        projects[name] = {
            "tag": newest and newest["tag_name"],
            "prerelease": bool(newest and newest["prerelease"]),
            "license": (repo["license"] or {}).get("spdx_id"),
            "website": website_of(repo["homepage"]),
            "upstream": get(f"/repos/taumatix/{name}/contents/UPSTREAM.md", missing_ok=True) is not None,
        }
    return projects


def main():
    count, errors = check_pages()
    try:
        projects = public_projects()
    except (OSError, ValueError) as exc:
        errors.append(f"could not read the GitHub API ({exc}); the landing page was not compared")
    else:
        errors += [f"index.html: {e}" for e in check_landing((ROOT / "index.html").read_text(), projects)]
        errors += check_websites(projects)
    cname = (ROOT / "CNAME").read_text().strip()
    if cname != "taumatix.dev":
        errors.append(f"CNAME is {cname!r}, want 'taumatix.dev'")

    if errors:
        print("\n".join(errors))
        return 1
    print(f"ok: {count} pages, landing page matches {len(projects)} public projects")
    return 0


if __name__ == "__main__":
    sys.exit(main())
