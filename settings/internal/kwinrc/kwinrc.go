// Package kwinrc reads and writes keys of the user's kwinrc. Reading goes
// through libchiyuki's kde.ReadConfig (the whole cascade, escapes
// undone); writing goes through kwriteconfig6, which keeps the rest of the
// file as it is, escapes what needs it and replaces the file safely.
package kwinrc

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Kasull-454/libchiyuki/kde"
)

// Name is the file, by its KConfig name.
const Name = "kwinrc"

// Path is the user's kwinrc, the one kwriteconfig6 writes.
func Path() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, Name), nil
}

// Get reads key in group: false where the key is not set.
func Get(group, key string) (string, bool) {
	return kde.ReadConfig(Name).Get(group, key)
}

// Bool reads a bool key; def where it is not set.
func Bool(group, key string, def bool) bool {
	v, ok := Get(group, key)
	if !ok {
		return def
	}
	return strings.EqualFold(strings.TrimSpace(v), "true")
}

// Write sets key in group to value. bool asks kwriteconfig6 to write it as
// KConfig writes a bool.
func Write(group, key, value string, bool bool) error {
	args := []string{"--group", group, "--key", key}
	if bool {
		args = append(args, "--type", "bool")
	}
	return kwriteconfig(append(args, value)...)
}

// Delete removes key from group, so that its default applies.
func Delete(group, key string) error {
	return kwriteconfig("--group", group, "--key", key, "--delete")
}

func kwriteconfig(args ...string) error {
	path, err := Path()
	if err != nil {
		return err
	}
	out, err := exec.Command("kwriteconfig6", append([]string{"--file", path}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("kwriteconfig6: %v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Backup copies kwinrc to kwinrc.<suffix>.bak the first time only, so the
// copy stays the kwinrc from before the first write. It returns the copy's
// path, "" where there was no kwinrc to copy.
func Backup(suffix string) (string, error) {
	src, err := Path()
	if err != nil {
		return "", err
	}
	dst := src + "." + suffix + ".bak"
	if _, err := os.Stat(dst); err == nil {
		return dst, nil
	}
	data, err := os.ReadFile(src)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return dst, os.WriteFile(dst, data, 0o600)
}
