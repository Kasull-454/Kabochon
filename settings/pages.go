package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// tabIcons are the tabs' drawer icons.
var tabIcons = map[string]string{
	"Layout": "view-split-left-right", "Focus & Mouse": "input-mouse", "Animations": "media-playback-start",
	"Appearance": "draw-brush", "Gestures & Overview": "input-touchpad", "Window Rules": "window", "Advanced": "configure",
}

func tabName(t *Tab) string { return tr(t.Title) }

// page is a tab's page: its groups as a form, with Apply, Discard and
// Defaults in the header.
func (a *settingsApp) page(tab *Tab) *kirigo.Page {
	pg := &kirigo.Page{Title: tabName(tab), Key: "tab-" + tab.Title}
	pg.Content = func(c *ui.Context, pc *kirigo.PageContext) {
		a.status(c, pc)
		kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
			for gi := range tab.Groups {
				a.group(c, pc, f, &tab.Groups[gi])
			}
		})
	}
	return pg
}

// actions are the page's header buttons, set each frame: Apply only while
// something is to save.
func (a *settingsApp) actions(tab *Tab) []kirigo.Action {
	acts := []kirigo.Action{
		{Text: tr("Defaults"), Icon: "edit-reset", Do: func() { a.store.Defaults(tab); a.result = "" }},
	}
	if len(a.store.Changed()) > 0 {
		acts = append(acts,
			kirigo.Action{Text: tr("Discard changes"), Icon: "edit-undo", Do: func() { a.store.Discard(); a.result = "" }},
			kirigo.Action{Text: tr("Apply"), Icon: "dialog-ok-apply", Do: a.apply})
	}
	return acts
}

func (a *settingsApp) apply() {
	a.failed = nil
	n, err := a.store.Save(kwinrcWriter)
	a.failed = err
	if n > 0 {
		a.result = trn("1 setting saved in kwinrc.", "{n} settings saved in kwinrc.", n)
	}
}

// status is the page's top: what is not saved, the last save's outcome.
func (a *settingsApp) status(c *ui.Context, pc *kirigo.PageContext) {
	if n := len(a.store.Changed()); n > 0 {
		kirigo.InlineMessage(c, pc, kirigo.Information, trn("1 unsaved change: Apply writes it to kwinrc.", "{n} unsaved changes: Apply writes them to kwinrc.", n))
	}
	if a.failed != nil {
		kirigo.InlineMessage(c, pc, kirigo.Error, a.failed.Error())
	} else if a.result != "" {
		kirigo.InlineMessage(c, pc, kirigo.Positive, a.result)
	}
}

func (a *settingsApp) group(c *ui.Context, pc *kirigo.PageContext, f *kirigo.Form, g *Group) {
	f.Section(tr(g.Title))
	if g.Note != "" {
		ui.Text(c, tr(g.Note)).TextColor(pc.Palette.MutedText)
	}
	radios := radioSets(g)
	for si := range g.Settings {
		s := &g.Settings[si]
		if s.Widget == "radio" {
			for _, set := range radios {
				if set[0] == s {
					a.radioRow(c, f, set)
				}
			}
			continue
		}
		a.row(c, pc, f, s)
	}
}

func (a *settingsApp) radioRow(c *ui.Context, f *kirigo.Form, set []*Setting) {
	choice := a.store.radio[set[0].Key]
	f.Row(tr(set[0].Label), func() {
		ui.RadioGroup(c.Key(set[0].Key), func() {
			for _, s := range set {
				if ui.Radio(c.Key(s.Key), &choice, s.Key, tr(s.Text)).Tooltip(tr(s.Tooltip)).Changed() {
					a.store.pickRadio(set, choice)
				}
			}
		}).Label(tr(set[0].Label))
	})
}

func (a *settingsApp) row(c *ui.Context, pc *kirigo.PageContext, f *kirigo.Form, s *Setting) {
	fl := a.store.fields[s.Key]
	label, tip := tr(s.Label), tr(s.Tooltip)
	f.Row(label, func() {
		switch s.Widget {
		case "switch":
			if ui.Switch(c.Key(s.Key), &fl.on).Tooltip(tip).Label(tr(s.Text)).Changed() {
				fl.changed()
			}
			ui.Text(c, tr(s.Text)).TextColor(pc.Palette.ViewText).Shrink(1)
		case "number":
			if ui.NumberInput(c.Key(s.Key), &fl.num, s.Min, s.Max, s.Step).Tooltip(tip).Label(label).Changed() {
				fl.changed()
			}
			if s.Suffix != "" {
				ui.Text(c, s.Suffix).TextColor(pc.Palette.MutedText)
			}
			if s.Special != "" && fl.num == s.Min {
				ui.Text(c, tr(s.Special)).TextColor(pc.Palette.MutedText)
			}
		case "select":
			labels := make([]string, len(s.Choices))
			for i, ch := range s.Choices {
				labels[i] = tr(ch.Label)
			}
			if ui.Select(c.Key(s.Key), &fl.str, labels).Tooltip(tip).Label(label).Changed() {
				fl.changed()
			}
		case "color":
			if ui.ColorWell(c.Key(s.Key+"/well"), &fl.color).Label(label).Changed() {
				fl.colorPicked()
			}
			if ui.TextInput(c.Key(s.Key), &fl.str).Width(220).Placeholder(tr("default")).Tooltip(tip).Label(label).Changed() {
				fl.changed()
			}
		case "textarea", "editor":
			lines := s.Lines
			if lines == 0 {
				lines = 4
			}
			if ui.TextArea(c.Key(s.Key), &fl.str).Lines(lines, max(lines, 12)).Font("monospace").Grow(1).
				Placeholder(s.Placeholder).Tooltip(tip).Label(label).Changed() {
				fl.changed()
			}
		default:
			if ui.TextInput(c.Key(s.Key), &fl.str).Grow(1).Placeholder(tr(s.Placeholder)).Tooltip(tip).Label(label).Changed() {
				fl.changed()
			}
		}
	})
}
