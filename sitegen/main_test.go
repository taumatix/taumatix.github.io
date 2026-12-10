package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const config = `{
  "repo": "demo", "title": "demo", "description": "d", "headline": "A *small* <demo>",
  "lede": "l", "status": "beta", "license": "Apache-2.0", "install": "go get demo",
  "pages": [{"slug": "start", "title": "Start", "summary": "s", "nav": true}]
}`

// project writes a repository with a website and returns the website directory.
func project(t *testing.T, files map[string]string) string {
	t.Helper()
	repo := t.TempDir()
	defaults := map[string]string{
		"go.mod":            "module demo\n",
		"site/site.json":    config,
		"site/src/index.md": "## Why\n\n[start](/start/#run-it)\n",
		"site/src/start.md": "## Run it\n\n```go include=example.go#run\n```\n",
		"example.go":        "package demo\n\nfunc f() {\n\t// site:begin run\n\tif true {\n\t}\n\t// site:end run\n}\n",
	}
	for name, body := range files {
		defaults[name] = body
	}
	for name, body := range defaults {
		path := filepath.Join(repo, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(repo, "site")
}

func TestGenerateThenCheck(t *testing.T) {
	site := project(t, nil)
	if err := run(site, "", false); err != nil {
		t.Fatal(err)
	}
	if err := run(site, "", true); err != nil {
		t.Fatalf("a fresh build is reported stale: %v", err)
	}
	start, err := os.ReadFile(filepath.Join(site, "public", "start", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(start), "if true {\n}") {
		t.Errorf("the included region is missing or still indented:\n%s", start)
	}
	index, err := os.ReadFile(filepath.Join(site, "public", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if want := `A <span class="grad">small</span> &lt;demo&gt;`; !strings.Contains(string(index), want) {
		t.Errorf("headline: want %s", want)
	}
	for _, name := range []string{"public/CNAME", "public/assets/style.css", "go.mod"} {
		if _, err := os.Stat(filepath.Join(site, name)); err != nil {
			t.Error(err)
		}
	}

	if err := os.WriteFile(filepath.Join(site, "src", "index.md"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(site, "", true); err == nil || !strings.Contains(err.Error(), "index.html") {
		t.Errorf("a changed source: got %v, want index.html reported stale", err)
	}
}

func TestBuildFails(t *testing.T) {
	for name, tc := range map[string]struct {
		file, body, want string
	}{
		"broken page link":     {"site/src/index.md", "[x](/nowhere/)", "broken link /nowhere/"},
		"broken anchor":        {"site/src/index.md", "[x](/start/#gone)", "no anchor /start/#gone"},
		"relative link":        {"site/src/index.md", "[x](start/)", "must start with /"},
		"missing repo file":    {"site/src/index.md", "[x](https://github.com/taumatix/demo/blob/main/NOPE.md)", "NOPE.md is not in the repository"},
		"missing region":       {"site/src/start.md", "```go include=example.go#nope\n```", `no region "nope"`},
		"include outside repo": {"site/src/start.md", "```go include=../../etc/hosts\n```", "escapes"},
		"unknown field":        {"site/site.json", strings.Replace(config, `"lede"`, `"leed"`, 1), "leed"},
		"unknown status":       {"site/site.json", strings.Replace(config, `"beta"`, `"ga"`, 1), "want stable, beta"},
	} {
		t.Run(name, func(t *testing.T) {
			site := project(t, map[string]string{tc.file: tc.body})
			err := run(site, "", false)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want an error containing %q", err, tc.want)
			}
		})
	}
}
