// Command kabochon-settings-dummy is a trial of Kabochon's settings window
// made with libchiyuki: one switch that turns the KWin script Mouse Tiler
// on and off in kwinrc, to try reading and writing kwinrc and telling KWin
// before the real settings are moved here.
package main

import (
	"log"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// AppID names the app: its window class and its group in chiyukiappsrc.
const AppID = "kabochon-settings-dummy"

// scriptID is the KWin script the switch drives.
const scriptID = "mousetiler"

type dummy struct {
	app kirigo.App
	// on is the switch, as kwinrc says it.
	on bool
	// loaded is what KWin says; loadErr why it could not be asked.
	loaded  bool
	loadErr error
	// failed is the last write's error, done what went well.
	failed error
	done   string
	backup string
	// recheck asks the next frame to read KWin again: set from a timer,
	// read on the UI's goroutine.
	recheck atomic.Bool
}

// frame runs before each frame, on the UI's goroutine.
func (d *dummy) frame(*ui.Context) {
	if d.recheck.Swap(false) {
		d.refresh()
	}
}

// refresh reads kwinrc and KWin again.
func (d *dummy) refresh() {
	d.on = scriptEnabled(scriptID)
	d.loaded, d.loadErr = scriptLoaded(scriptID)
}

func (d *dummy) toggled() {
	d.failed, d.done = nil, ""
	if err := setScript(scriptID, d.on); err != nil {
		d.failed = err
	} else if d.on {
		d.done = "Mouse Tiler abilitato in kwinrc."
	} else {
		d.done = "Mouse Tiler disabilitato in kwinrc."
	}
	d.backup, _ = backupKwinrc()
	// KWin loads and unloads scripts a moment later
	w := d.app.Window
	time.AfterFunc(500*time.Millisecond, func() {
		d.recheck.Store(true)
		if w != nil {
			w.Invalidate()
		}
	})
	d.refresh()
}

func (d *dummy) page() *kirigo.Page {
	return &kirigo.Page{
		Title: "Script KWin",
		Key:   "scripts",
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			ui.Text(c, "Prova della finestra di Impostazioni di Kabochon: questo interruttore scrive [Plugins] mousetilerEnabled in kwinrc e avvisa KWin, come fa Impostazioni di sistema.").
				TextColor(pc.Palette.ViewText)
			kirigo.FormLayout(c, pc, func(f *kirigo.Form) {
				f.Section("Mouse Tiler")
				f.Row("Abilitato", func() {
					if ui.Switch(c, &d.on).Changed() {
						d.toggled()
					}
				})
				f.Row("In KWin", func() {
					state := "non in esecuzione"
					switch {
					case d.loadErr != nil:
						state = "sconosciuto (" + d.loadErr.Error() + ")"
					case d.loaded:
						state = "in esecuzione"
					}
					ui.Text(c, state).TextColor(pc.Palette.MutedText)
				})
			})
			switch {
			case d.failed != nil:
				kirigo.InlineMessage(c, pc, kirigo.Error, d.failed.Error())
			case d.done != "":
				kirigo.InlineMessage(c, pc, kirigo.Positive, d.done)
			}
			if d.backup != "" {
				kirigo.InlineMessage(c, pc, kirigo.Information, "La copia di kwinrc prima della prima modifica è in "+d.backup+".")
			}
			ui.Row(c).Children(func() {
				if ui.Button(c, "Rileggi").Clicked() {
					d.refresh()
				}
			})
		},
	}
}

func main() {
	mygo.App.SetName(AppID)
	d := &dummy{}
	d.refresh()
	d.app.Title = "Impostazioni di Kabochon (prova)"
	d.app.AppID = AppID
	d.app.Frame = d.frame
	d.app.Pages.Push(d.page())
	mygo.App.WhenReady(func() {
		d.app.NewWindow(mygo.WindowOptions{Width: 760, Height: 480})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
