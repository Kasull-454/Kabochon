package main

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/Kabochon/settings/internal/kwin"
	"github.com/Kasull-454/Kabochon/settings/internal/kwinrc"
)

// backupSuffix names the copy of kwinrc made before the window's first
// save: ~/.config/kwinrc.kabochon-settings.bak.
const backupSuffix = "kabochon-settings"

// field is a setting's value while the window edits it: text is what
// kwinrc would hold, the others are what its widget binds to.
type field struct {
	s    *Setting
	text string

	on    bool     // switch, radio
	num   float64  // number
	str   string   // text, textarea, editor, color, select (the choice's label)
	color ui.Color // color, when str is a hex color
}

// set shows text in the field's widget.
func (f *field) set(text string) {
	f.text = text
	switch f.s.Widget {
	case "switch", "radio":
		f.on = strings.EqualFold(strings.TrimSpace(text), "true")
	case "number":
		f.num, _ = strconv.ParseFloat(strings.TrimSpace(text), 64)
	case "select":
		f.str = text
		for _, c := range f.s.Choices {
			if c.Value == text {
				f.str = tr(c.Label)
			}
		}
	default:
		f.str = text
		if c, ok := parseHex(text); ok {
			f.color = c
		}
	}
}

// changed takes the widget's value back into text.
func (f *field) changed() {
	switch f.s.Widget {
	case "switch", "radio":
		f.text = strconv.FormatBool(f.on)
	case "number":
		f.text = formatNumber(f.s.Type, f.num)
	case "select":
		for _, c := range f.s.Choices {
			if tr(c.Label) == f.str {
				f.text = c.Value
			}
		}
	default:
		f.text = f.str
		if c, ok := parseHex(f.str); ok {
			f.color = c
		}
	}
}

// colorPicked writes the swatch's color into the text, as #rrggbb[aa].
func (f *field) colorPicked() {
	c := f.color
	f.str = fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	if c.A != 255 {
		f.str += fmt.Sprintf("%02x", c.A)
	}
	f.changed()
}

func formatNumber(typ string, v float64) string {
	if typ == "Double" {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return strconv.FormatInt(int64(math.Round(v)), 10)
}

var hexColor = regexp.MustCompile(`^#([0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

// parseHex reads #rgb, #rgba, #rrggbb and #rrggbbaa; a CSS name or a
// Plasma role (accent, highlight 20%) is no hex color.
func parseHex(s string) (ui.Color, bool) {
	s = strings.TrimSpace(s)
	if !hexColor.MatchString(s) {
		return ui.Color{}, false
	}
	return ui.Hex(s), true
}

// same tells whether two texts are the same value of setting s: numbers
// and bools by their value, the rest as text.
func same(s *Setting, a, b string) bool {
	switch s.Type {
	case "Bool":
		return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
	case "UInt", "Int", "Double":
		x, err1 := strconv.ParseFloat(strings.TrimSpace(a), 64)
		y, err2 := strconv.ParseFloat(strings.TrimSpace(b), 64)
		if err1 == nil && err2 == nil {
			return x == y
		}
	}
	return a == b
}

// Store holds the window's values: what kwinrc has (saved) and what the
// window shows (the fields).
type Store struct {
	schema *Schema
	fields map[string]*field
	order  []*field
	saved  map[string]string
	// radio is each radio group's choice, by the group's first key.
	radio map[string]string
	// read reads a key: kwinrc.Get, replaced by the tests.
	read func(group, key string) (string, bool)
}

func newStore(s *Schema) *Store {
	st := &Store{schema: s, fields: map[string]*field{}, saved: map[string]string{}, radio: map[string]string{}, read: kwinrc.Get}
	for ti := range s.Tabs {
		for gi := range s.Tabs[ti].Groups {
			for si := range s.Tabs[ti].Groups[gi].Settings {
				set := &s.Tabs[ti].Groups[gi].Settings[si]
				f := &field{s: set}
				st.fields[set.Key] = f
				st.order = append(st.order, f)
			}
		}
	}
	return st
}

// Load reads kwinrc again and shows it, dropping what was not saved.
func (st *Store) Load() {
	for _, f := range st.order {
		v, ok := st.read(st.schema.Group, f.s.Key)
		if !ok {
			v = f.s.Default
		}
		st.saved[f.s.Key] = v
		f.set(v)
	}
	st.syncRadios()
}

// Discard shows the saved values again.
func (st *Store) Discard() {
	for _, f := range st.order {
		f.set(st.saved[f.s.Key])
	}
	st.syncRadios()
}

// Defaults shows the defaults of one tab; nothing is saved until Save.
func (st *Store) Defaults(tab *Tab) {
	for _, g := range tab.Groups {
		for _, s := range g.Settings {
			st.fields[s.Key].set(s.Default)
		}
	}
	st.syncRadios()
}

// radioGroups are the radio settings of a group, by its first key.
func radioSets(g *Group) [][]*Setting {
	var sets [][]*Setting
	var cur []*Setting
	for i := range g.Settings {
		s := &g.Settings[i]
		if s.Widget == "radio" {
			cur = append(cur, s)
			continue
		}
		if len(cur) > 0 {
			sets = append(sets, cur)
			cur = nil
		}
	}
	if len(cur) > 0 {
		sets = append(sets, cur)
	}
	return sets
}

// syncRadios sets each radio group's choice from its bools: the first one
// on (the KCM page does the same), else the first.
func (st *Store) syncRadios() {
	for ti := range st.schema.Tabs {
		for gi := range st.schema.Tabs[ti].Groups {
			for _, set := range radioSets(&st.schema.Tabs[ti].Groups[gi]) {
				choice := set[0].Key
				for _, s := range set {
					if st.fields[s.Key].on {
						choice = s.Key
						break
					}
				}
				st.radio[set[0].Key] = choice
			}
		}
	}
}

// pickRadio makes key the radio group's choice: it on, the others off.
func (st *Store) pickRadio(set []*Setting, key string) {
	st.radio[set[0].Key] = key
	for _, s := range set {
		f := st.fields[s.Key]
		f.on = s.Key == key
		f.changed()
	}
}

// Changed lists the keys whose value differs from kwinrc's.
func (st *Store) Changed() []*field {
	var out []*field
	for _, f := range st.order {
		if !same(f.s, f.text, st.saved[f.s.Key]) {
			out = append(out, f)
		}
	}
	return out
}

// writer is what Save writes with: kwinrc and KWin, replaced by the tests.
type writer struct {
	backup      func() (string, error)
	write       func(group, key, value string, bool bool) error
	remove      func(group, key string) error
	reconfigure func() error
	// standalone applies standaloneBorder and standaloneOverview (kabochon-mode standalone); nil does nothing
	standalone func() error
}

// the settings that load or unload Kabochon Border and Kabochon Overview in Plasma mode
var standaloneKeys = map[string]bool{"standaloneBorder": true, "standaloneOverview": true}

var kwinrcWriter = writer{
	backup:      func() (string, error) { return kwinrc.Backup(backupSuffix) },
	write:       kwinrc.Write,
	remove:      kwinrc.Delete,
	reconfigure: kwin.ReconfigureEffects,
	standalone:  kwin.ApplyStandalone,
}

// Save writes the changed keys as the KCM page does: a value equal to its
// default is removed from kwinrc rather than written. Then the effects are
// told; the script sees kwinrc change by itself. It returns how many keys
// it wrote.
func (st *Store) Save(w writer) (int, error) {
	changed := st.Changed()
	if len(changed) == 0 {
		return 0, nil
	}
	if _, err := w.backup(); err != nil {
		return 0, fmt.Errorf("%s: %w", tr("kwinrc backup"), err)
	}
	var errs []error
	n := 0
	standalone := false
	for _, f := range changed {
		standalone = standalone || standaloneKeys[f.s.Key]
		var err error
		if same(f.s, f.text, f.s.Default) {
			err = w.remove(st.schema.Group, f.s.Key)
		} else {
			err = w.write(st.schema.Group, f.s.Key, f.text, f.s.Type == "Bool")
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", f.s.Key, err))
			continue
		}
		st.saved[f.s.Key] = f.text
		n++
	}
	if n > 0 {
		if err := w.reconfigure(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", tr("effects"), err))
		}
		if standalone && w.standalone != nil {
			if err := w.standalone(); err != nil {
				errs = append(errs, fmt.Errorf("kabochon-mode standalone: %w", err))
			}
		}
	}
	return n, errors.Join(errs...)
}
