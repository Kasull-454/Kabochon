package main

import (
	"embed"
	"encoding/json"
	"os"
	"strconv"
	"strings"
)

// The window's texts are in English, as schema.json has them; i18n/<lang>.json
// translates them, keyed by the English text. A text with no translation
// shows in English. These are not po/<lang>.po: tools/i18n-check.sh wants
// every text of po/kabochon.pot translated in a .po, so a .po with only the
// settings would stop a release.
//
//go:embed i18n/*.json
var catalogs embed.FS

// lang is the language the window shows, from the environment.
var lang = detectLang()

// catalog is lang's translations; nil shows English.
var catalog = loadCatalog(lang)

// detectLang reads LANGUAGE, LC_ALL, LC_MESSAGES and LANG, as gettext does,
// and keeps the first language there is a catalog for.
func detectLang() string {
	for _, name := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		v := os.Getenv(name)
		if v == "" {
			continue
		}
		for _, l := range strings.Split(v, ":") {
			l = strings.ToLower(l)
			if i := strings.IndexAny(l, "_.@"); i >= 0 {
				l = l[:i]
			}
			if l == "" || l == "c" || l == "posix" {
				continue
			}
			if _, err := catalogs.Open("i18n/" + l + ".json"); err == nil {
				return l
			}
			if l == "en" {
				return "en"
			}
		}
		return "en" // gettext stops at the first variable that is set
	}
	return "en"
}

func loadCatalog(l string) map[string]string {
	data, err := catalogs.ReadFile("i18n/" + l + ".json")
	if err != nil {
		return nil
	}
	m := map[string]string{}
	if json.Unmarshal(data, &m) != nil {
		return nil
	}
	return m
}

// tr is text in the window's language.
func tr(text string) string {
	if t, ok := catalog[text]; ok && t != "" {
		return t
	}
	return text
}

// trn is a count's text: one for 1, many (with {n}) for the others.
func trn(one, many string, n int) string {
	if n == 1 {
		return tr(one)
	}
	return strings.ReplaceAll(tr(many), "{n}", strconv.Itoa(n))
}
