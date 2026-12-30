// Command kabochon-settings, Impostazioni di Kabochon (Kabochon Settings),
// is Kabochon's settings window made with libchiyuki, in place of the KCM
// page: a tab per drawer entry, every setting of schema.json in it, saved
// in kwinrc's [Script-kabochon].
//
// Not here yet: the Shortcuts tab, the custom editors of the KCM page
// (their keys show the raw text), the niri import, the translations of
// the settings' labels.
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// AppID names the app: its window class and its group in chiyukiappsrc.
const AppID = "kabochon-settings"

type settingsApp struct {
	app    kirigo.App
	schema *Schema
	store  *Store
	// current is the tab shown, by its title.
	current string
	pages   map[string]*kirigo.Page
	// result and failed are the last save's.
	result string
	failed error
	// logos are the sidebar's icon, for a dark and a light scheme.
	logos logos
}

// newSettingsApp is the app's state before its window, on the first tab.
func newSettingsApp(schema *Schema, st *Store) *settingsApp {
	a := &settingsApp{schema: schema, store: st, pages: map[string]*kirigo.Page{}, logos: loadLogos()}
	a.app.Title = tr("Kabochon Settings")
	a.app.AppID = AppID
	a.app.Frame = a.frame
	// the app's icon at the top of the sidebar, left of its name, is the
	// button that collapses it (kiriGO's ToggleLogo), as in Chiyuki Settings
	a.app.Sidebar = kirigo.Sidebar{Collapsible: true, KeepButtons: true, CollapseLabel: tr("Collapse"), ExpandLabel: tr("Expand"),
		LogoImage: a.logos.forScheme(a.app.Palette().Dark), LogoSize: logoSize}
	a.show(schema.Tabs[0].Title)
	return a
}

func (a *settingsApp) tab(title string) *Tab {
	for i := range a.schema.Tabs {
		if a.schema.Tabs[i].Title == title {
			return &a.schema.Tabs[i]
		}
	}
	return nil
}

// show opens a tab.
func (a *settingsApp) show(title string) {
	a.current = title
	t := a.tab(title)
	if t == nil {
		return
	}
	pg, ok := a.pages[title]
	if !ok {
		pg = a.page(t)
		a.pages[title] = pg
	}
	a.app.Pages.ReplaceAll(pg)
	if a.app.Window != nil {
		a.app.Window.Invalidate()
	}
}

// frame runs before each frame: the drawer, with the unsaved count of each
// tab, and the shown page's header buttons.
func (a *settingsApp) frame(*ui.Context) {
	// the color scheme can change while the window is open
	a.app.Sidebar.LogoImage = a.logos.forScheme(a.app.Palette().Dark)
	changed := map[string]bool{}
	for _, f := range a.store.Changed() {
		changed[f.s.Key] = true
	}
	d := a.app.Drawer[:0]
	for i := range a.schema.Tabs {
		t := &a.schema.Tabs[i]
		n := 0
		for _, g := range t.Groups {
			for _, s := range g.Settings {
				if changed[s.Key] {
					n++
				}
			}
		}
		act := kirigo.Action{Text: tabName(t), Icon: tabIcons[t.Title], Key: t.Title, Checked: t.Title == a.current,
			Do: func() { a.show(t.Title) }}
		if n > 0 {
			act.Subtitle = trn("1 change", "{n} changes", n)
		}
		d = append(d, act)
	}
	a.app.Drawer = d
	if t := a.tab(a.current); t != nil {
		if pg := a.pages[a.current]; pg != nil {
			pg.Actions = a.actions(t)
		}
	}
}

func main() {
	schema, err := loadSchema(schemaJSON)
	if err != nil {
		log.Fatalf("schema.json: %v", err)
	}
	mygo.App.SetName(AppID)
	st := newStore(schema)
	st.Load()
	a := newSettingsApp(schema, st)
	mygo.App.WhenReady(func() {
		w := a.app.NewWindow(mygo.WindowOptions{Width: 1100, Height: 760})
		if err := w.SetIcon(iconDark); err != nil {
			log.Print(err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
