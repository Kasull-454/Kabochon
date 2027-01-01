package main

import (
	"errors"
	"strconv"
	"testing"
)

func testSchema(t *testing.T) *Schema {
	t.Helper()
	s, err := loadSchema(schemaJSON)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// fakeKwinrc is [Script-kabochon] in memory, with what was written to it.
type fakeKwinrc struct {
	values       map[string]string
	wrote        []string
	removed      []string
	backups      int
	reconfigured int
}

func (k *fakeKwinrc) store(s *Schema) *Store {
	st := newStore(s)
	st.read = func(group, key string) (string, bool) {
		v, ok := k.values[key]
		return v, ok
	}
	st.Load()
	return st
}

func (k *fakeKwinrc) writer() writer {
	return writer{
		backup: func() (string, error) { k.backups++; return "bak", nil },
		write: func(group, key, value string, bool bool) error {
			if group != "Script-kabochon" {
				return errors.New("wrong group " + group)
			}
			k.values[key] = value
			k.wrote = append(k.wrote, key)
			return nil
		},
		remove: func(group, key string) error {
			delete(k.values, key)
			k.removed = append(k.removed, key)
			return nil
		},
		reconfigure: func() error { k.reconfigured++; return nil },
	}
}

func TestSchemaIsComplete(t *testing.T) {
	s := testSchema(t)
	if s.Group != "Script-kabochon" || s.File != "kwinrc" {
		t.Errorf("group %q file %q", s.Group, s.File)
	}
	n := 0
	seen := map[string]bool{}
	widgets := map[string]bool{"switch": true, "radio": true, "number": true, "select": true, "color": true, "text": true, "textarea": true, "editor": true}
	for _, tab := range s.Tabs {
		for _, g := range tab.Groups {
			for _, set := range g.Settings {
				n++
				if seen[set.Key] {
					t.Errorf("%s twice", set.Key)
				}
				seen[set.Key] = true
				if !widgets[set.Widget] {
					t.Errorf("%s: unknown widget %q", set.Key, set.Widget)
				}
				if set.Widget == "select" && len(set.Choices) == 0 {
					t.Errorf("%s: a select with no choices", set.Key)
				}
				if set.Widget == "number" {
					d, err := strconv.ParseFloat(set.Default, 64)
					if err != nil || d < set.Min || d > set.Max {
						t.Errorf("%s: default %q outside %v..%v", set.Key, set.Default, set.Min, set.Max)
					}
				}
				if set.Widget == "switch" && set.Text == "" && set.Label == "" {
					t.Errorf("%s: a switch with neither label nor text", set.Key)
				}
			}
		}
	}
	// definition.ts has 143 keys; hotkeyOverlayEntries belongs to the Shortcuts tab
	if n != 145 {
		t.Errorf("%d settings, want 145", n)
	}
}

func TestLoadReadsKwinrcElseDefault(t *testing.T) {
	k := &fakeKwinrc{values: map[string]string{"gapsInnerHorizontal": "15", "insertHintUseAccent": "true"}}
	st := k.store(testSchema(t))
	if f := st.fields["gapsInnerHorizontal"]; f.num != 15 || f.text != "15" {
		t.Errorf("gapsInnerHorizontal: %v %q", f.num, f.text)
	}
	if f := st.fields["gapsOuterTop"]; f.num != 16 {
		t.Errorf("gapsOuterTop should be its default 16, got %v", f.num)
	}
	if !st.fields["insertHintUseAccent"].on {
		t.Error("insertHintUseAccent should be on")
	}
	if len(st.Changed()) != 0 {
		t.Errorf("nothing changed yet, got %d", len(st.Changed()))
	}
}

func TestSaveWritesChangesAndDropsDefaults(t *testing.T) {
	k := &fakeKwinrc{values: map[string]string{"gapsInnerHorizontal": "15"}}
	st := k.store(testSchema(t))

	gaps := st.fields["gapsInnerHorizontal"]
	gaps.num = 16 // back to its default: removed, not written
	gaps.changed()
	top := st.fields["gapsOuterTop"]
	top.num = 20
	top.changed()
	ring := st.fields["insertHintUseAccent"]
	ring.on = !ring.on
	ring.changed()

	n, err := st.Save(k.writer())
	if err != nil || n != 3 {
		t.Fatalf("Save: %d, %v", n, err)
	}
	if _, ok := k.values["gapsInnerHorizontal"]; ok || len(k.removed) != 1 {
		t.Errorf("gapsInnerHorizontal should be removed: %v", k.values)
	}
	if k.values["gapsOuterTop"] != "20" {
		t.Errorf("gapsOuterTop: %q", k.values["gapsOuterTop"])
	}
	if k.backups != 1 || k.reconfigured != 1 {
		t.Errorf("backups %d, reconfigured %d", k.backups, k.reconfigured)
	}
	if len(st.Changed()) != 0 {
		t.Error("everything is saved")
	}
	if n, _ := st.Save(k.writer()); n != 0 || k.reconfigured != 1 {
		t.Error("a save with nothing to write should touch nothing")
	}
}

func TestSelectStoresTheValue(t *testing.T) {
	k := &fakeKwinrc{values: map[string]string{}}
	st := k.store(testSchema(t))
	f := st.fields["focusFollowsMouseModifier"]
	if f.str != "Always" {
		t.Fatalf("label of the default: %q", f.str)
	}
	f.str = "Meta"
	f.changed()
	f2 := st.fields["tabIndicatorStyle"]
	f2.str = "Tab bar with titles"
	f2.changed()
	if f.text != "Meta" || f2.text != "tabs" {
		t.Errorf("stored %q and %q", f.text, f2.text)
	}
}

func TestRadioIsOneChoice(t *testing.T) {
	k := &fakeKwinrc{values: map[string]string{"scrollingLazy": "false", "scrollingCentered": "true"}}
	st := k.store(testSchema(t))
	if st.radio["scrollingLazy"] != "scrollingCentered" {
		t.Fatalf("choice: %q", st.radio["scrollingLazy"])
	}
	var set []*Setting
	for _, tab := range st.schema.Tabs {
		for gi := range tab.Groups {
			for _, s := range radioSets(&tab.Groups[gi]) {
				if s[0].Key == "scrollingLazy" {
					set = s
				}
			}
		}
	}
	if len(set) != 4 {
		t.Fatalf("the centering radio has %d choices, want 4", len(set))
	}
	st.pickRadio(set, "scrollingOnOverflow")
	for _, s := range set {
		if st.fields[s.Key].on != (s.Key == "scrollingOnOverflow") {
			t.Errorf("%s is %v", s.Key, st.fields[s.Key].on)
		}
	}
}

func TestDefaultsOfATab(t *testing.T) {
	k := &fakeKwinrc{values: map[string]string{"gapsInnerHorizontal": "15", "tabIndicatorWidth": "16"}}
	st := k.store(testSchema(t))
	st.Defaults(&st.schema.Tabs[0]) // Layout
	if st.fields["gapsInnerHorizontal"].num != 16 {
		t.Error("the Layout tab's gaps should be back to 16")
	}
	if st.fields["tabIndicatorWidth"].text != "16" {
		t.Error("another tab's setting should stay")
	}
}

func TestNumbersCompareByValue(t *testing.T) {
	s := &Setting{Type: "Double"}
	if !same(s, "1", "1.0") || same(s, "1", "1.5") {
		t.Error("Double comparison")
	}
	if formatNumber("UInt", 15.4) != "15" || formatNumber("Double", 0.5) != "0.5" {
		t.Error("formatNumber")
	}
}

func TestColorPicked(t *testing.T) {
	f := &field{s: &Setting{Widget: "color", Type: "String"}}
	f.set("#7fc8ff80")
	if f.color.R != 0x7f || f.color.A != 0x80 {
		t.Fatalf("parsed %v", f.color)
	}
	f.colorPicked()
	if f.text != "#7fc8ff80" {
		t.Errorf("text %q", f.text)
	}
	f.set("accent")
	if f.str != "accent" {
		t.Error("a Plasma role stays text")
	}
}

// Kabochon Overview on its own is applied (kabochon-mode standalone) only when one of their keys changed
func TestSaveAppliesStandaloneOnlyWhenItChanged(t *testing.T) {
	k := &fakeKwinrc{values: map[string]string{}}
	st := k.store(testSchema(t))
	calls := 0
	w := k.writer()
	w.standalone = func() error { calls++; return nil }

	top := st.fields["gapsOuterTop"]
	top.num = 20
	top.changed()
	if _, err := st.Save(w); err != nil || calls != 0 {
		t.Fatalf("another key: %d calls, %v", calls, err)
	}
	border := st.fields["standaloneOverview"]
	border.on = true
	border.changed()
	if _, err := st.Save(w); err != nil || calls != 1 {
		t.Fatalf("standaloneOverview: %d calls, %v", calls, err)
	}
	if k.values["standaloneOverview"] != "true" {
		t.Errorf("standaloneOverview was not written: %q", k.values["standaloneOverview"])
	}
}
