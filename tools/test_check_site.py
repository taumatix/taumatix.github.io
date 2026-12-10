"""Tests for the comparison between the landing page and what GitHub reports."""
import pathlib
import sys
import unittest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import check_site  # noqa: E402


def card(name="alpha", version="v0.2.0", attr=" data-version", status="beta",
         license_tag="Apache-2.0", cmd=None, kind="Library", lang="Go", links=None):
    cmd = cmd or f"go get github.com/taumatix/{name}"
    links = [f"https://pkg.go.dev/github.com/taumatix/{name}"] if links is None else links
    anchors = "".join(f'<a href="{url}">x</a>' for url in links)
    return (
        f'<article class="card" data-repo="{name}">'
        f'<div class="card-top"><h3><a href="https://github.com/taumatix/{name}">{name}</a></h3>'
        f'<span class="version"{attr}>{version}</span></div>'
        f'<div class="tags"><span class="tag kind lib">{kind}</span><span class="tag">{lang}</span>'
        f'<span class="tag plain">{license_tag}</span></div>'
        f'<div class="status status-{status}"><b>x</b></div>'
        f'<div class="cmd mono">{cmd}</div><div class="card-links">{anchors}</div></article>'
    )


def page(cards, libs=1, tools=0, go=1, swift=0, pins=1, apache=1, pin_rows=("alpha",), group=None):
    """Each card goes in the group its status names, or all in `group` to misplace them."""
    total = libs + tools
    groups = "".join(
        f'<h3 id="{level}">{level}</h3>'
        + "".join(c for c in cards if (group or c.split("status status-")[1].split('"')[0]) == level)
        for level in ("stable", "beta", "experimental"))
    rows = "".join(f"<tr><td>{n}</td><td>y</td></tr>" for n in pin_rows)
    return (
        f'<span class="eyebrow"><span class="dot"></span> {libs} libraries and {tools} tools, all released and installable</span>'
        f'<div class="stat"><b>{libs} + {tools}</b><span>libraries and tools</span></div>'
        f'<div class="stat"><b>{go} + {swift}</b><span>Go and Swift</span></div>'
        f'<div class="stat"><b>{pins} / {total}</b><span>declare an UPSTREAM.md</span></div>'
        f'<div class="stat"><b>{apache} / {total}</b><span>Apache-2.0 licensed</span></div>'
        f'{groups}'
        f'<section id="pins"><table><tbody>{rows}</tbody></table></section>'
    )


def repo(tag="v0.2.0", prerelease=False, license_id="Apache-2.0", upstream=True, website=None):
    return {"tag": tag, "prerelease": prerelease, "license": license_id, "upstream": upstream,
            "website": website}


class LandingPage(unittest.TestCase):
    def assertDrift(self, html, repos, needle):
        errors = check_site.check_landing(html, repos)
        self.assertTrue(any(needle in e for e in errors), f"no {needle!r} in {errors}")

    def test_a_page_that_matches_has_no_errors(self):
        self.assertEqual(check_site.check_landing(page([card()]), {"alpha": repo()}), [])

    def test_a_public_repo_without_a_card(self):
        self.assertDrift(page([card()]), {"alpha": repo(), "beta": repo()}, "'beta' has no card")

    def test_a_card_without_a_public_repo(self):
        self.assertDrift(page([card()]), {}, "'alpha' is not a public repository")

    def test_a_stale_version(self):
        self.assertDrift(page([card(version="v0.12.0")]), {"alpha": repo("v1.0.0")}, "newest release is v1.0.0")

    def test_beta_after_1_0(self):
        html = page([card(version="v1.0.0", status="beta")])
        self.assertDrift(html, {"alpha": repo("v1.0.0")}, "status beta means pre-1.0")

    def test_stable_before_1_0(self):
        self.assertDrift(page([card(status="stable")]), {"alpha": repo()}, "status stable needs 1.0")

    def test_experimental_is_allowed_at_any_version(self):
        html = page([card(version="v1.0.0", status="experimental")])
        self.assertEqual(check_site.check_landing(html, {"alpha": repo("v1.0.0")}), [])

    def test_a_newer_prerelease_must_be_installed_by_name(self):
        html = page([card(version="v0.2.0-beta.1", attr="",
                          cmd="go install github.com/taumatix/alpha/cmd/a@latest")])
        self.assertDrift(html, {"alpha": repo("v0.2.0-beta.1", prerelease=True)}, "@latest skips")

    def test_a_prerelease_badge_must_not_be_refreshed_to_the_older_stable(self):
        html = page([card(version="v0.2.0-beta.1",
                          cmd="go get github.com/taumatix/alpha@v0.2.0-beta.1")])
        self.assertDrift(html, {"alpha": repo("v0.2.0-beta.1", prerelease=True)}, "drop data-version")

    def test_a_card_outside_its_maturity_group(self):
        self.assertDrift(page([card()], group="stable"), {"alpha": repo()}, "belongs in the beta group")

    def test_a_card_outside_every_group(self):
        html = card() + page([], libs=1)
        self.assertDrift(html, {"alpha": repo()}, "belongs in the beta group")

    def test_a_go_library_links_its_godoc(self):
        self.assertDrift(page([card(links=[])]), {"alpha": repo()}, "link its GoDoc")

    def test_another_modules_godoc_does_not_count(self):
        links = ["https://pkg.go.dev/github.com/taumatix/alpha-other"]
        self.assertDrift(page([card(links=links)]), {"alpha": repo()}, "link its GoDoc")

    def test_a_cli_that_is_also_a_library_links_its_godoc(self):
        html = page([card(kind="CLI + library", links=[])], libs=0, tools=1)
        self.assertDrift(html, {"alpha": repo()}, "link its GoDoc")

    def test_a_program_needs_no_godoc(self):
        html = page([card(kind="Server", links=[])], libs=0, tools=1)
        self.assertEqual(check_site.check_landing(html, {"alpha": repo()}), [])

    def test_a_website_is_linked_beside_the_godoc(self):
        repos = {"alpha": repo(website="https://alpha.example")}
        self.assertDrift(page([card()]), repos, "link its website")
        both = card(links=["https://alpha.example/", "https://pkg.go.dev/github.com/taumatix/alpha"])
        self.assertEqual(check_site.check_landing(page([both]), repos), [])

    def test_a_homepage_that_is_godoc_or_github_is_not_a_website(self):
        self.assertIsNone(check_site.website_of("https://pkg.go.dev/github.com/taumatix/alpha"))
        self.assertIsNone(check_site.website_of("https://github.com/taumatix/alpha"))
        self.assertIsNone(check_site.website_of(""))
        self.assertIsNone(check_site.website_of(None))
        self.assertEqual(check_site.website_of("https://alpha.example"), "https://alpha.example")

    def test_a_project_without_its_own_website(self):
        for website in (None, "https://alpha.example"):
            errors = check_site.check_websites({"alpha": repo(website=website)})
            self.assertIn("https://alpha.taumatix.dev/", errors[0])
        self.assertEqual(check_site.check_websites({"alpha": repo(website="https://alpha.taumatix.dev/")}), [])

    def test_a_prerelease_godoc_link_names_the_version(self):
        shown = dict(version="v0.2.0-beta.1", attr="", cmd="go get github.com/taumatix/alpha@v0.2.0-beta.1")
        repos = {"alpha": repo("v0.2.0-beta.1", prerelease=True)}
        self.assertDrift(page([card(**shown)]), repos, "GoDoc link must name v0.2.0-beta.1")

    def test_a_correct_prerelease_card(self):
        html = page([card(version="v0.2.0-beta.1", attr="",
                          links=["https://pkg.go.dev/github.com/taumatix/alpha@v0.2.0-beta.1/mods"],
                          cmd="go get github.com/taumatix/alpha@v0.2.0-beta.1")])
        self.assertEqual(check_site.check_landing(html, {"alpha": repo("v0.2.0-beta.1", prerelease=True)}), [])

    def test_a_stable_card_must_keep_refreshing_its_badge(self):
        self.assertDrift(page([card(attr="")]), {"alpha": repo()}, "add data-version")

    def test_a_stale_version_in_the_install_command(self):
        html = page([card(lang="Swift", cmd='.package(url: "https://github.com/taumatix/alpha", from: "0.1.0")')],
                    go=0, swift=1)
        self.assertDrift(html, {"alpha": repo()}, "install command names 0.1.0")

    def test_a_wrong_license(self):
        self.assertDrift(page([card()]), {"alpha": repo(license_id="GPL-2.0")}, "license")

    def test_gpl_or_later_matches_what_github_detects(self):
        html = page([card(license_tag="GPL-2.0-or-later")], apache=0)
        self.assertEqual(check_site.check_landing(html, {"alpha": repo(license_id="GPL-2.0")}), [])

    def test_a_missing_pin_row(self):
        self.assertDrift(page([card()], pin_rows=()), {"alpha": repo()}, "no row in the pin table")

    def test_stale_counts(self):
        self.assertDrift(page([card()], libs=4, tools=4), {"alpha": repo()}, "libraries and tools")
        self.assertDrift(page([card()], apache=0), {"alpha": repo()}, "Apache-2.0 licensed")
        self.assertDrift(page([card()], pins=0), {"alpha": repo()}, "declare an UPSTREAM.md")
        self.assertDrift(page([card()], go=0, swift=1), {"alpha": repo()}, "Go and Swift")


if __name__ == "__main__":
    unittest.main()
