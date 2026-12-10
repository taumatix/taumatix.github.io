package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	renderer "github.com/yuin/goldmark/renderer/html"

	"github.com/taumatix/taumatix.github.io/assets"
)

// Config is site.json.
type Config struct {
	Repo        string `json:"repo"`
	Title       string `json:"title"`
	Description string `json:"description"`
	// Headline is the landing page heading; *words* take the gradient.
	Headline string `json:"headline"`
	Lede     string `json:"lede"`
	// Status is stable, beta or experimental.
	Status string `json:"status"`
	// Prerelease names the version to show when the newest release is a
	// pre-release, which GitHub's releases/latest skips.
	Prerelease string `json:"prerelease,omitempty"`
	License    string `json:"license"`
	Install    string `json:"install"`
	// GoDoc is the API reference of a library.
	GoDoc      string `json:"godoc,omitempty"`
	FooterNote string `json:"footer_note,omitempty"`
	Pages      []Page `json:"pages"`
}

// Page is one documentation page, written in src/<Slug>.md.
type Page struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	// Nav puts the page in the header, which has room for about three.
	Nav bool `json:"nav,omitempty"`
}

var statuses = map[string]string{"stable": "Stable", "beta": "Beta", "experimental": "Experimental"}

var (
	headlineAccent = regexp.MustCompile(`\*([^*]+)\*`)
	includeFence   = regexp.MustCompile("(?m)^```([a-z]*)[ \t]+include=([^ \t\n#]+)(?:#([A-Za-z0-9_-]+))?[ \t]*\n```[ \t]*$")
	href           = regexp.MustCompile(`(?:href|src)="([^"]+)"`)
	anchorID       = regexp.MustCompile(`\sid="([^"]+)"`)
	heading2       = regexp.MustCompile(`(?s)<h2 id="([^"]+)">(.*?)</h2>`)
	htmlTag        = regexp.MustCompile(`<[^>]+>`)
)

// Build returns the website as a map of slash-separated path to content.
func Build(dir, repo string) (map[string][]byte, error) {
	cfg, err := load(filepath.Join(dir, "site.json"))
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{
		"CNAME":     []byte(cfg.Repo + ".taumatix.dev\n"),
		".nojekyll": nil,
	}
	themeFiles, err := fs.ReadDir(assets.Theme, ".")
	if err != nil {
		return nil, err
	}
	for _, f := range themeFiles {
		data, err := assets.Theme.ReadFile(f.Name())
		if err != nil {
			return nil, err
		}
		files["assets/"+f.Name()] = data
	}

	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(renderer.WithUnsafe()),
	)
	render := func(slug string) (string, error) {
		src, err := os.ReadFile(filepath.Join(dir, "src", slug+".md"))
		if err != nil {
			return "", err
		}
		src, err = include(src, repo)
		if err != nil {
			return "", fmt.Errorf("%s.md: %w", slug, err)
		}
		var out bytes.Buffer
		if err := md.Convert(src, &out); err != nil {
			return "", fmt.Errorf("%s.md: %w", slug, err)
		}
		s := strings.ReplaceAll(out.String(), "<table>", `<div class="table-wrap"><table>`)
		return strings.ReplaceAll(s, "</table>", "</table></div>"), nil
	}

	data := view{Config: cfg, StatusLabel: statuses[cfg.Status]}
	for _, name := range []string{"CHANGELOG.md", "UPSTREAM.md", "ROADMAP.md"} {
		if _, err := os.Stat(filepath.Join(repo, name)); err == nil {
			data.RepoFiles = append(data.RepoFiles, name)
		}
	}
	// The headline is escaped first, so only the span added here is markup.
	data.HeadlineHTML = template.HTML(headlineAccent.ReplaceAllString(html.EscapeString(cfg.Headline), `<span class="grad">$1</span>`))

	body, err := render("index")
	if err != nil {
		return nil, err
	}
	data.Canonical, data.Body = "/", template.HTML(body)
	if files["index.html"], err = execute("landing", data); err != nil {
		return nil, err
	}

	for i, page := range cfg.Pages {
		body, err := render(page.Slug)
		if err != nil {
			return nil, err
		}
		d := data
		d.Current, d.Canonical, d.Body = page, "/"+page.Slug+"/", template.HTML(body)
		for _, m := range heading2.FindAllStringSubmatch(body, -1) {
			d.TOC = append(d.TOC, tocEntry{ID: m[1], Text: template.HTML(htmlTag.ReplaceAllString(m[2], ""))})
		}
		if i > 0 {
			d.Prev = &cfg.Pages[i-1]
		}
		if i+1 < len(cfg.Pages) {
			d.Next = &cfg.Pages[i+1]
		}
		if files[page.Slug+"/index.html"], err = execute("doc", d); err != nil {
			return nil, err
		}
	}
	data.Canonical = "/404.html"
	if files["404.html"], err = execute("notfound", data); err != nil {
		return nil, err
	}
	return files, checkLinks(files, cfg, repo)
}

func load(path string) (Config, error) {
	var cfg Config
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("%s: %w", path, err)
	}
	for name, value := range map[string]string{
		"repo": cfg.Repo, "title": cfg.Title, "description": cfg.Description, "headline": cfg.Headline,
		"lede": cfg.Lede, "license": cfg.License, "install": cfg.Install,
	} {
		if value == "" {
			return cfg, fmt.Errorf("%s: %q is required", path, name)
		}
	}
	if statuses[cfg.Status] == "" {
		return cfg, fmt.Errorf("%s: status is %q, want stable, beta or experimental", path, cfg.Status)
	}
	if len(cfg.Pages) == 0 {
		return cfg, fmt.Errorf("%s: pages is empty", path)
	}
	seen := map[string]bool{"index": true, "assets": true, "404": true}
	for _, p := range cfg.Pages {
		if p.Slug == "" || p.Title == "" || p.Summary == "" || strings.ContainsAny(p.Slug, "/\\. ") {
			return cfg, fmt.Errorf("%s: page %+v needs a slug, a title and a summary", path, p)
		}
		if seen[p.Slug] {
			return cfg, fmt.Errorf("%s: slug %q is taken", path, p.Slug)
		}
		seen[p.Slug] = true
	}
	return cfg, nil
}

// include replaces an empty fence "```go include=path#region" with the file, or
// with the lines between "site:begin region" and "site:end region", so a snippet
// can be code the repository's tests compile.
func include(src []byte, repo string) ([]byte, error) {
	var errs []error
	out := includeFence.ReplaceAllFunc(src, func(m []byte) []byte {
		g := includeFence.FindSubmatch(m)
		lang, path, region := string(g[1]), string(g[2]), string(g[3])
		data, err := readInside(repo, path)
		if err != nil {
			errs = append(errs, err)
			return m
		}
		text := string(data)
		if region != "" {
			if text, err = cut(text, region); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", path, err))
				return m
			}
		}
		return []byte("```" + lang + "\n" + strings.TrimRight(text, "\n") + "\n```")
	})
	return out, errors.Join(errs...)
}

func readInside(repo, path string) ([]byte, error) {
	root, err := os.OpenRoot(repo)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return root.ReadFile(path)
}

// cut returns the lines of a region, with the first line's indentation removed.
func cut(text, region string) (string, error) {
	var lines []string
	var inside, closed bool
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		marker := func(word string) bool {
			i := slices.Index(fields, word)
			return i >= 0 && i+1 < len(fields) && fields[i+1] == region
		}
		switch {
		case marker("site:begin"):
			inside = true
		case marker("site:end"):
			inside, closed = false, true
		case inside:
			lines = append(lines, line)
		}
	}
	if !closed || len(lines) == 0 {
		return "", fmt.Errorf("no region %q between site:begin and site:end", region)
	}
	indent := lines[0][:len(lines[0])-len(strings.TrimLeft(lines[0], " \t"))]
	for i := range lines {
		lines[i] = strings.TrimPrefix(lines[i], indent)
	}
	return strings.Join(lines, "\n"), nil
}

// checkLinks fails on a link to a page, anchor or repository file that is not there.
func checkLinks(files map[string][]byte, cfg Config, repo string) error {
	ids := map[string]map[string]bool{}
	for name, data := range files {
		if strings.HasSuffix(name, ".html") {
			ids[name] = map[string]bool{}
			for _, m := range anchorID.FindAllSubmatch(data, -1) {
				ids[name][string(m[1])] = true
			}
		}
	}
	ours := "https://github.com/taumatix/" + cfg.Repo
	var wrong []string
	for name := range ids {
		for _, m := range href.FindAllSubmatch(files[name], -1) {
			link := html.UnescapeString(string(m[1]))
			if rest, ok := strings.CutPrefix(link, ours); ok {
				for _, kind := range []string{"/blob/main/", "/tree/main/"} {
					if path, ok := strings.CutPrefix(rest, kind); ok {
						path, _, _ = strings.Cut(path, "#")
						if _, err := os.Stat(filepath.Join(repo, filepath.FromSlash(path))); err != nil {
							wrong = append(wrong, fmt.Sprintf("%s: %s is not in the repository", name, path))
						}
					}
				}
				continue
			}
			if strings.Contains(link, "://") || strings.HasPrefix(link, "mailto:") {
				continue
			}
			path, anchor, _ := strings.Cut(link, "#")
			target := name
			if path != "" {
				if !strings.HasPrefix(path, "/") {
					wrong = append(wrong, fmt.Sprintf("%s: link %q must start with / or be a full URL", name, link))
					continue
				}
				target = strings.TrimPrefix(path, "/")
				if target == "" || strings.HasSuffix(target, "/") {
					target += "index.html"
				}
				if _, ok := files[target]; !ok {
					wrong = append(wrong, fmt.Sprintf("%s: broken link %s", name, link))
					continue
				}
			}
			if anchor != "" && !ids[target][anchor] {
				wrong = append(wrong, fmt.Sprintf("%s: no anchor %s", name, link))
			}
		}
	}
	if len(wrong) == 0 {
		return nil
	}
	slices.Sort(wrong)
	return errors.New(strings.Join(wrong, "\n"))
}
