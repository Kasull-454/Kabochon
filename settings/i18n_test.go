package main

import (
	"os"
	"regexp"
	"testing"
)

// The tests run in English whatever the machine's language; a test that
// wants Italian says so with italian(t).
func TestMain(m *testing.M) {
	lang, catalog = "en", nil
	os.Exit(m.Run())
}

func italian(t *testing.T) {
	t.Helper()
	lang, catalog = "it", loadCatalog("it")
	if catalog == nil {
		t.Fatal("no i18n/it.json")
	}
	t.Cleanup(func() { lang, catalog = "en", nil })
}

// every text the window shows of schema.json has its Italian: a setting
// added to definition.ts needs a line in i18n/it.json too
func TestItalianCoversTheSchema(t *testing.T) {
	italian(t)
	s := testSchema(t)
	need := func(where, text string) {
		if text != "" && catalog[text] == "" {
			t.Errorf("%s: no Italian for %q", where, text)
		}
	}
	for _, tab := range s.Tabs {
		need("tab", tab.Title)
		for _, g := range tab.Groups {
			need(tab.Title+" group", g.Title)
			need(g.Title+" note", g.Note)
			for _, set := range g.Settings {
				need(set.Key, set.Label)
				need(set.Key, set.Text)
				need(set.Key, set.Tooltip)
				for _, c := range set.Choices {
					need(set.Key+" choice", c.Label)
				}
			}
		}
	}
}

// the window's own texts, as the code asks for them
func TestItalianCoversTheApp(t *testing.T) {
	italian(t)
	src := ""
	for _, f := range []string{"main.go", "pages.go", "store.go"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src += string(data)
	}
	n := 0
	for _, m := range regexp.MustCompile(`\btrn?\("((?:[^"\\]|\\.)+)"(?:, "((?:[^"\\]|\\.)+)")?`).FindAllStringSubmatch(src, -1) {
		for _, text := range m[1:] {
			if text == "" {
				continue
			}
			n++
			if catalog[text] == "" {
				t.Errorf("no Italian for %q", text)
			}
		}
	}
	if n < 10 {
		t.Errorf("found only %d texts in the code: the pattern is wrong", n)
	}
}

// placeholders and the like keep what must not change
func TestItalianKeepsPlaceholders(t *testing.T) {
	italian(t)
	for en, it := range catalog {
		for _, mark := range []string{"{n}", "%"} {
			if regexp.MustCompile(regexp.QuoteMeta(mark)).FindAllString(en, -1) != nil &&
				len(regexp.MustCompile(regexp.QuoteMeta(mark)).FindAllString(en, -1)) != len(regexp.MustCompile(regexp.QuoteMeta(mark)).FindAllString(it, -1)) {
				t.Errorf("%q: %q in %q but not as often in %q", en, mark, en, it)
			}
		}
	}
}

func TestDetectLang(t *testing.T) {
	for _, c := range []struct{ language, lcAll, lang, want string }{
		{"", "", "it_IT.UTF-8", "it"},
		{"", "", "de_DE.UTF-8", "en"},
		{"it:en", "", "de_DE.UTF-8", "it"},
		{"", "C", "it_IT.UTF-8", "en"},
		{"", "", "", "en"},
	} {
		t.Setenv("LANGUAGE", c.language)
		t.Setenv("LC_ALL", c.lcAll)
		t.Setenv("LC_MESSAGES", "")
		t.Setenv("LANG", c.lang)
		if got := detectLang(); got != c.want {
			t.Errorf("LANGUAGE=%q LC_ALL=%q LANG=%q: %q, want %q", c.language, c.lcAll, c.lang, got, c.want)
		}
	}
}

func TestSelectInItalian(t *testing.T) {
	italian(t)
	k := &fakeKwinrc{values: map[string]string{}}
	st := k.store(testSchema(t))
	f := st.fields["focusFollowsMouseModifier"]
	if f.str != "Sempre" {
		t.Fatalf("label of the default: %q", f.str)
	}
	f.str = "Maiusc"
	f.changed()
	if f.text != "Shift" {
		t.Errorf("the value stays English: %q", f.text)
	}
}
