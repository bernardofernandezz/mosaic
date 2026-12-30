// Package docs has no code. Its tests keep the links between the documents alive, and the indexes complete.
package docs

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	codeBlock   = regexp.MustCompile("(?ms)^ *```.*?^ *```$")
	link        = regexp.MustCompile(`\]\(([^)\s]+)\)|(?:src|href)="([^"]+)"`)
	heading     = regexp.MustCompile(`(?m)^#+ (.+)$`)
	punctuation = regexp.MustCompile(`[^\p{L}\p{N}\-_ ]`)
)

func TestLinks(t *testing.T) {
	const root = ".."
	links := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "dist", "node_modules":
				return filepath.SkipDir
			}
		}
		if filepath.Ext(path) != ".md" {
			return nil
		}
		for _, match := range link.FindAllStringSubmatch(read(t, path), -1) {
			target := match[1] + match[2]
			if strings.Contains(target, ":") { // another website
				continue
			}
			links++
			name, anchor, _ := strings.Cut(target, "#")
			destination := path
			if name != "" {
				destination = filepath.Join(filepath.Dir(path), name)
			}
			if _, err := os.Stat(destination); err != nil {
				t.Errorf("%s: %s does not exist", path, target)
			} else if anchor != "" && !hasHeading(read(t, destination), anchor) {
				t.Errorf("%s: %s: no such heading", path, target)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if links == 0 {
		t.Error("no link was found, so this test proves nothing")
	}
}

// Nobody finds a page that its index does not list. The website also makes its menu from the one of the user guide.
func TestEveryPageIsInItsIndex(t *testing.T) {
	for pages, index := range map[string]string{
		"user/*.md":       "user/README.md",
		"operations/*.md": "README.md",
		"internals/*.md":  "README.md",
		"adr/*.md":        "adr/README.md",
	} {
		paths, err := filepath.Glob(pages)
		if err != nil {
			t.Fatal(err)
		}
		if len(paths) == 0 {
			t.Errorf("%s matches no page, so this test proves nothing", pages)
		}
		document := read(t, index)
		for _, path := range paths {
			page, err := filepath.Rel(filepath.Dir(index), path)
			if err != nil {
				t.Fatal(err)
			}
			if path != filepath.FromSlash(index) && !strings.Contains(document, "]("+filepath.ToSlash(page)+")") {
				t.Errorf("%s does not list %s", index, path)
			}
		}
	}
}

// read returns a document without its code blocks.
func read(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return codeBlock.ReplaceAllString(string(content), "")
}

// hasHeading makes anchors from headings as GitHub does.
func hasHeading(document, anchor string) bool {
	for _, match := range heading.FindAllStringSubmatch(document, -1) {
		text := punctuation.ReplaceAllString(strings.ToLower(match[1]), "")
		if strings.ReplaceAll(text, " ", "-") == anchor {
			return true
		}
	}
	return false
}
