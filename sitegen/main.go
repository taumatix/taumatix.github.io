// Command sitegen builds a project website at <repo>.taumatix.dev from Markdown.
//
// It reads <dir>/site.json and <dir>/src/*.md and writes <dir>/public, which is
// committed and published as it is. Run it from a Go repository with
//
//	//go:generate go run github.com/taumatix/taumatix.github.io/sitegen@VERSION -dir site
//
// With -check it writes nothing and fails if <dir>/public is out of date.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

func main() {
	dir := flag.String("dir", "site", "directory holding site.json and src/")
	repo := flag.String("repo", "", "repository root, for include= and links to its files (default: parent of -dir)")
	check := flag.Bool("check", false, "fail if public/ differs from what would be generated")
	flag.Parse()
	if err := run(*dir, *repo, *check); err != nil {
		fmt.Fprintln(os.Stderr, "sitegen:", err)
		os.Exit(1)
	}
}

func run(dir, repo string, check bool) error {
	if repo == "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		repo = filepath.Dir(abs)
	}
	files, err := Build(dir, repo)
	if err != nil {
		return err
	}
	out := filepath.Join(dir, "public")
	if check {
		return compare(out, files)
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	for name, data := range files {
		target := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
	}
	// A nested module keeps the website out of the repository's Go module download.
	if _, err := os.Stat(filepath.Join(repo, "go.mod")); err == nil {
		stub := "// Keeps the website out of the Go module download.\nmodule site\n"
		return os.WriteFile(filepath.Join(dir, "go.mod"), []byte(stub), 0o644)
	}
	return nil
}

// compare reports every file of out that is missing, stale or not generated.
func compare(out string, files map[string][]byte) error {
	var wrong []string
	for name, data := range files {
		got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(name)))
		if err != nil || !bytes.Equal(got, data) {
			wrong = append(wrong, name)
		}
	}
	err := filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(out, path)
		if err != nil {
			return err
		}
		if _, ok := files[filepath.ToSlash(rel)]; !ok {
			wrong = append(wrong, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(wrong) == 0 {
		return nil
	}
	slices.Sort(wrong)
	return fmt.Errorf("%s is out of date, run sitegen again: %v", out, wrong)
}
