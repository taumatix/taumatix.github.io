// Package assets holds the taumatix.dev theme, shared with the project websites.
package assets

import "embed"

// Theme is every file a project website serves under /assets/.
//
//go:embed style.css docs.css site.js docs.js logo.png favicon.svg apple-touch-icon.png
var Theme embed.FS
