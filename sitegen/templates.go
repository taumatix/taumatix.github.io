package main

import (
	"bytes"
	"html/template"
)

type view struct {
	Config
	StatusLabel  string
	HeadlineHTML template.HTML
	Canonical    string
	Body         template.HTML
	Current      Page
	Prev, Next   *Page
	TOC          []tocEntry
	RepoFiles    []string
}

type tocEntry struct {
	ID   string
	Text template.HTML
}

var fileLabels = map[string]string{"CHANGELOG.md": "Changelog", "UPSTREAM.md": "Upstream pins", "ROADMAP.md": "Roadmap"}

func execute(name string, data view) ([]byte, error) {
	var out bytes.Buffer
	err := templates.ExecuteTemplate(&out, name, data)
	return out.Bytes(), err
}

var templates = template.Must(template.New("site").Funcs(template.FuncMap{
	"fileLabel": func(name string) string { return fileLabels[name] },
}).Parse(`
{{define "head" -}}
<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{if .Current.Title}}{{.Current.Title}} | {{.Repo}}{{else}}{{.Title}}{{end}}</title>
  <meta name="description" content="{{if .Current.Summary}}{{.Current.Summary}}{{else}}{{.Description}}{{end}}">
  <link rel="canonical" href="https://{{.Repo}}.taumatix.dev{{.Canonical}}">
  <link rel="icon" href="/assets/favicon.svg" type="image/svg+xml">
  <link rel="apple-touch-icon" href="/assets/apple-touch-icon.png">
  <meta property="og:title" content="{{.Title}}">
  <meta property="og:description" content="{{.Description}}">
  <meta property="og:image" content="https://taumatix.dev/assets/og.png">
  <meta property="og:url" content="https://{{.Repo}}.taumatix.dev{{.Canonical}}">
  <meta name="twitter:card" content="summary_large_image">
  <link rel="stylesheet" href="/assets/style.css">
  <link rel="stylesheet" href="/assets/docs.css">
</head>
<body>
<header class="site-header">
  <div class="wrap">
    <a class="brand" href="/">
      <img src="/assets/logo.png" width="32" height="32" alt="">
      {{.Repo}} <small>by Taumatix</small>
    </a>
    <nav class="nav" aria-label="Primary">
      {{range .Pages}}{{if .Nav}}<a href="/{{.Slug}}/">{{.Title}}</a>
      {{end}}{{end}}{{if .GoDoc}}<a href="{{.GoDoc}}">Go reference</a>
      {{end}}<a href="https://taumatix.dev/">taumatix.dev</a>
    </nav>
    <div class="header-actions">
      <a class="btn" href="https://github.com/taumatix/{{.Repo}}">
        <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82a7.6 7.6 0 0 1 4 0c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8z"/></svg>
        GitHub
      </a>
      <button class="btn icon-btn" id="theme" type="button" aria-label="Toggle colour theme">
        <svg viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><path d="M8 1a7 7 0 1 0 0 14V1z"/><circle cx="8" cy="8" r="6.25" fill="none" stroke="currentColor" stroke-width="1.5"/></svg>
      </button>
    </div>
  </div>
</header>
<main>
{{end}}

{{define "foot" -}}
</main>
<footer class="site-footer">
  <div class="wrap">
    <div>&copy; 2026 Taumatix. {{.License}}.{{if .FooterNote}} {{.FooterNote}}{{end}}</div>
    <nav aria-label="Footer">
      <a href="https://github.com/taumatix/{{.Repo}}">Source</a>
      {{range .RepoFiles}}<a href="https://github.com/taumatix/{{$.Repo}}/blob/main/{{.}}">{{fileLabel .}}</a>
      {{end}}<a href="https://taumatix.dev/">taumatix.dev</a>
    </nav>
  </div>
</footer>
<script src="/assets/site.js"></script>
<script src="/assets/docs.js"></script>
</body>
</html>
{{end}}

{{define "landing" -}}
{{template "head" .}}<div class="hero">
  <div class="wrap">
    <div class="hero-copy">
      <span class="eyebrow" data-repo="{{.Repo}}"><span class="dot"></span> {{.StatusLabel}} &middot; {{if .Prerelease}}<span>{{.Prerelease}}</span>{{else}}<span data-version>latest release</span>{{end}}</span>
      <h1>{{.HeadlineHTML}}</h1>
      <p class="lede">{{.Lede}}</p>
      <div class="hero-actions">
        <a class="btn primary" href="/{{(index .Pages 0).Slug}}/">{{(index .Pages 0).Title}}</a>
        {{if .GoDoc}}<a class="btn" href="{{.GoDoc}}">Go reference</a>{{else}}<a class="btn" href="https://github.com/taumatix/{{.Repo}}">Source on GitHub</a>{{end}}
      </div>
      <div class="install-chip mono"><span class="prompt">$</span> {{.Install}}</div>
    </div>
    <img class="hero-logo" src="/assets/logo.png" width="360" height="360" alt="Taumatix logo: a robot at the centre of a circuit, with language logos around it">
  </div>
</div>
<section>
  <div class="wrap content">
{{.Body}}  </div>
</section>
<section class="alt">
  <div class="wrap">
    <div class="section-head"><h2>Documentation</h2></div>
    <div class="cards">
      {{range .Pages}}<article class="card"><div class="card-top"><h3><a href="/{{.Slug}}/">{{.Title}}</a></h3></div><p>{{.Summary}}</p></article>
      {{end}}</div>
  </div>
</section>
{{template "foot" .}}{{end}}

{{define "doc" -}}
{{template "head" .}}<div class="wrap docs">
  <aside class="side">
    <details open>
      <summary>Documentation</summary>
      <ul>
        <li><a href="/">Overview</a></li>
        {{range .Pages}}<li><a href="/{{.Slug}}/"{{if eq .Slug $.Current.Slug}} aria-current="page"{{end}}>{{.Title}}</a></li>
        {{end}}{{if .GoDoc}}<li><a href="{{.GoDoc}}">Go reference</a></li>
        {{end}}</ul>
    </details>
  </aside>
  <article class="content">
    <h1>{{.Current.Title}}</h1>
    {{if gt (len .TOC) 2}}<nav class="toc" aria-label="On this page">{{range .TOC}}<a href="#{{.ID}}">{{.Text}}</a>{{end}}</nav>
    {{end}}{{.Body}}
    <nav class="pager" aria-label="Pages">
      <span>{{with .Prev}}<a href="/{{.Slug}}/">&larr; {{.Title}}</a>{{end}}</span>
      <span>{{with .Next}}<a href="/{{.Slug}}/">{{.Title}} &rarr;</a>{{end}}</span>
    </nav>
  </article>
</div>
{{template "foot" .}}{{end}}

{{define "notfound" -}}
{{template "head" .}}<div class="article">
  <p class="meta mono">404</p>
  <h1>That page does not exist.</h1>
  <p>It may have moved. Start again from the <a href="/">{{.Repo}} overview</a>.</p>
</div>
{{template "foot" .}}{{end}}
`))
