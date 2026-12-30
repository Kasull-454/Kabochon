package main

import (
	"fmt"

	"github.com/Kasull-454/Kabochon/settings/internal/kwin"
	"github.com/Kasull-454/Kabochon/settings/internal/kwinrc"
)

// A KWin script's switch, as System Settings > KWin Scripts does it: the
// key <id>Enabled in kwinrc's [Plugins], then KWin is told over D-Bus.

// backupSuffix names the dummy's copy of kwinrc.
const backupSuffix = "kabochon-dummy"

func enabledKey(id string) string { return id + "Enabled" }

// scriptEnabled is off where the key is missing: KWin's default for a
// script whose metadata has no EnabledByDefault, as Mouse Tiler's.
func scriptEnabled(id string) bool { return kwinrc.Bool("Plugins", enabledKey(id), false) }

func scriptLoaded(id string) (bool, error) { return kwin.ScriptLoaded(id) }

func backupKwinrc() (string, error) { return kwinrc.Backup(backupSuffix) }

// setScript is the whole switch: the backup, kwinrc, then KWin.
func setScript(id string, on bool) error {
	if _, err := backupKwinrc(); err != nil {
		return fmt.Errorf("copia di kwinrc: %w", err)
	}
	if err := kwinrc.Write("Plugins", enabledKey(id), fmt.Sprint(on), true); err != nil {
		return err
	}
	return kwin.ApplyScript(id, on)
}
