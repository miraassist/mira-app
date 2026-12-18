package docs

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// LG-46 Every link into the guide names a key both guides have
// (docs/spec/i18n.md, decision 23).
func TestLG46_EveryLinkIntoTheGuideNamesAKeyBothGuidesHave(t *testing.T) {
	// Given the keys the page links to and the chapter of every bundled skill
	want := map[string]string{}
	page, err := os.ReadFile("../internal/ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"PAGE_CHAPTERS", "HOME_CHAPTERS", "VOICE_CHAPTER"} {
		decl := regexp.MustCompile(`(?s)const ` + name + ` = (.*?);\n`).FindSubmatch(page)
		if decl == nil {
			t.Fatalf("index.html has no const %s", name)
		}
		for _, m := range regexp.MustCompile(`"([a-z0-9-]+)"`).FindAllSubmatch(decl[1], -1) {
			want[string(m[1])] = "the page's " + name
		}
	}
	files, err := filepath.Glob("../skills/*/SKILL.md")
	if err != nil || len(files) == 0 {
		t.Fatalf("skills: %v %v", files, err)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		front, _, _ := strings.Cut(strings.TrimPrefix(string(raw), "---\n"), "\n---")
		var fm struct {
			Metadata struct {
				Mira struct {
					Chapter string `yaml:"chapter"`
				} `yaml:"mira"`
			} `yaml:"metadata"`
		}
		if err := yaml.Unmarshal([]byte(front), &fm); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if fm.Metadata.Mira.Chapter != "" {
			want[fm.Metadata.Mira.Chapter] = f
		}
	}
	// Then each is the key of exactly one heading in the German and in the English guide
	var keys [][]string
	for _, lang := range []string{"de", "en"} {
		headings, err := GuideHeadings(lang)
		if err != nil {
			t.Fatal(err)
		}
		for key, from := range want {
			if _, ok := headings[key]; !ok {
				t.Errorf("the guide %s has no key %q (named by %s)", lang, key, from)
			}
		}
		var all []string
		for key := range headings {
			all = append(all, key)
		}
		slices.Sort(all)
		keys = append(keys, all)
	}
	if !slices.Equal(keys[0], keys[1]) {
		t.Errorf("the guides have different keys:\nde %v\nen %v", keys[0], keys[1])
	}
}

// LG-46, its last line: no two headings of a guide share a key; a key without a heading
// below it is an error too.
func TestGuideKeyIsOnceAndAboveAHeading(t *testing.T) {
	if h, err := parseHeadings("de", []byte("<!-- id: a -->\n## Eins\n\n<!-- id: b -->\n### Zwei\n")); err != nil ||
		h["a"] != "Eins" || h["b"] != "Zwei" {
		t.Errorf("good: %v %v", h, err)
	}
	for text, want := range map[string]string{
		"<!-- id: a -->\n## Eins\n<!-- id: a -->\n## Zwei\n": `the key "a" is there twice`,
		"<!-- id: a -->\nText\n":                             `the key "a" has no heading`,
		"<!-- id: a -->\n# Titel\n":                          `the key "a" has no heading`,
		"<!-- id: a ->\n## Eins\n":                           "a key is written",
	} {
		if _, err := parseHeadings("de", []byte(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v", text, err)
		}
	}
}
