// Package kwin tells KWin, over D-Bus, that its settings changed.
package kwin

import (
	"errors"
	"fmt"
	"os/exec"

	"github.com/godbus/dbus/v5"
)

// Effects are Kabochon's compiled effects (effect-cpp/common/ReconfigureEffects.h).
var Effects = []string{"kabochon_decorations", "kabochon_motion", "kabochon_swipe", "kabochon_overview", "kabochon_desktop_switch"}

func object(path dbus.ObjectPath) (dbus.BusObject, error) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return nil, err
	}
	return conn.Object("org.kde.KWin", path), nil
}

// ReconfigureEffects makes the effects read kwinrc again, as KWin's own
// settings pages do: kwriteconfig6 sends no change notification, so their
// watchers never fire. The script needs nothing: it watches kwinrc
// itself (package/contents/ui/ConfigWatcher.qml). An effect that is not
// loaded is no error for KWin.
func ReconfigureEffects() error {
	obj, err := object("/Effects")
	if err != nil {
		return err
	}
	var errs []error
	for _, name := range Effects {
		if err := obj.Call("org.kde.kwin.Effects.reconfigureEffect", 0, name).Err; err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
		}
	}
	return errors.Join(errs...)
}

const scripting = "org.kde.kwin.Scripting"

// ScriptLoaded asks KWin whether the script id runs now.
func ScriptLoaded(id string) (bool, error) {
	obj, err := object("/Scripting")
	if err != nil {
		return false, err
	}
	var loaded bool
	err = obj.Call(scripting+".isScriptLoaded", 0, id).Store(&loaded)
	return loaded, err
}

// ApplyScript makes KWin follow [Plugins] <id>Enabled, as System Settings
// > KWin Scripts does: it stops the script when it is off, then loads the
// enabled scripts that do not run.
func ApplyScript(id string, on bool) error {
	obj, err := object("/Scripting")
	if err != nil {
		return err
	}
	if !on {
		var unloaded bool
		if err := obj.Call(scripting+".unloadScript", 0, id).Store(&unloaded); err != nil {
			return fmt.Errorf("unloadScript: %w", err)
		}
	}
	if err := obj.Call(scripting+".start", 0).Err; err != nil {
		return fmt.Errorf("start: %w", err)
	}
	return nil
}

// ApplyStandalone runs `kabochon-mode standalone`: in Plasma mode it loads or
// unloads Kabochon Border and Kabochon Overview as standaloneBorder and
// standaloneOverview say, and sets what KWin loads at login.
func ApplyStandalone() error {
	path, err := exec.LookPath("kabochon-mode")
	if err != nil {
		return err
	}
	if out, err := exec.Command(path, "--no-osd", "standalone").CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, out)
	}
	return nil
}
