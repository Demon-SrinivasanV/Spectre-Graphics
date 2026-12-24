package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	links    = regexp.MustCompile(`(?:src|href)="([^"]+)"|\]\(([^)\s]+)\)`)
	headings = regexp.MustCompile(`(?m)^#+ (.+)$`)
	blocks   = regexp.MustCompile("(?ms)^ *```.*?^ *```$")
	unsaid   = regexp.MustCompile(`[^\p{L}\p{N}\- _]`)
)

// anchors are the places of a page that a link can point to.
func anchors(page string) map[string]bool {
	m := map[string]bool{"": true}
	for _, h := range headings.FindAllStringSubmatch(page, -1) {
		m[strings.ReplaceAll(unsaid.ReplaceAllString(strings.ToLower(h[1]), ""), " ", "-")] = true
	}
	return m
}

// Links and pictures of the pages have to lead somewhere, and no picture may be
// left over.
func TestPages(t *testing.T) {
	root := filepath.Join("..", "..")
	read := func(p string) string {
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatal(err)
		}
		return blocks.ReplaceAllString(strings.ReplaceAll(string(b), "\r\n", "\n"), "")
	}
	if _, err := os.Stat(filepath.Join(root, "docs")); err != nil {
		t.Skip(err)
	}
	used := map[string]bool{}
	for _, p := range []string{"README.md", "docs/FONTS.md", "docs/ART.md", "docs/MOTION.md", "assets/CREDITS.md"} {
		page := read(p)
		n := 0
		for _, m := range links.FindAllStringSubmatch(page, -1) {
			l := m[1] + m[2]
			if strings.Contains(l, "://") {
				continue
			}
			n++
			file, place, _ := strings.Cut(l, "#")
			to := p
			if file != "" {
				to = filepath.ToSlash(filepath.Join(filepath.Dir(p), file))
			}
			used[to] = true
			if _, err := os.Stat(filepath.Join(root, to)); err != nil {
				t.Errorf("%s: %s leads nowhere", p, l)
			} else if place != "" && !anchors(read(to))[place] {
				t.Errorf("%s: %s has no part called %q", p, to, place)
			}
		}
		if n < 20 && p != "assets/CREDITS.md" {
			t.Errorf("%s: only %d links found", p, n)
		}
	}
	filepath.Walk(filepath.Join(root, "docs"), func(p string, i os.FileInfo, err error) error {
		if err != nil || i.IsDir() || i.Name() == ".DS_Store" {
			return err
		}
		if r, _ := filepath.Rel(root, p); !used[filepath.ToSlash(r)] {
			t.Errorf("no page shows %s", r)
		}
		return nil
	})
}
