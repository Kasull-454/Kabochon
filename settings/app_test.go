package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Every tab is built without a window: its groups are there, and a change
// shows up as unsaved. KABOCHON_SNAPSHOTS=<folder> also saves each tab as
// a PNG, to look at.
func TestEveryTabBuilds(t *testing.T) {
	italian(t)
	schema := testSchema(t)
	k := &fakeKwinrc{values: map[string]string{}}
	a := newSettingsApp(schema, k.store(schema))
	tt := ui.NewTester(a.app.View, 1100, 760)
	tt.Frame()
	out := os.Getenv("KABOCHON_SNAPSHOTS")
	for i := range schema.Tabs {
		tab := &schema.Tabs[i]
		if err := tt.Click(tabName(tab)); err != nil {
			t.Fatalf("drawer entry %q: %v", tabName(tab), err)
		}
		tt.Advance(2 * time.Second) // the page row's animation
		tt.Frame()
		if a.current != tab.Title {
			t.Fatalf("clicked %q, shows %q", tabName(tab), a.current)
		}
		texts := tt.Texts()
		if !slices.Contains(texts, tr(tab.Groups[0].Title)) {
			t.Errorf("%s: no first group %q on the page", tab.Title, tr(tab.Groups[0].Title))
		}
		if out != "" {
			f, err := os.Create(filepath.Join(out, "kabochon-settings-"+filepath.Base(tabName(tab))+".png"))
			if err != nil {
				t.Fatal(err)
			}
			png.Encode(f, tt.Image())
			f.Close()
		}
	}

	// a change: the drawer counts it and Apply appears
	f := a.store.fields["gapsOuterTop"]
	f.num = 20
	f.changed()
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Applica") {
		t.Error("no Apply button with a change")
	}
	if !tt.HasText("1 modifica") {
		t.Error("the drawer does not count the change")
	}
}
