package kwinrc

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeConfig points XDG_CONFIG_HOME at a temporary folder with this kwinrc
// and no system copies, so the user's kwinrc is never touched.
func fakeConfig(t *testing.T, kwinrc string) string {
	t.Helper()
	if _, err := exec.LookPath("kwriteconfig6"); err != nil {
		t.Skip("kwriteconfig6 is not installed")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_CONFIG_DIRS", filepath.Join(dir, "none"))
	path := filepath.Join(dir, "kwinrc")
	if err := os.WriteFile(path, []byte(kwinrc), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

const sample = `[Plugins]
mousetilerEnabled=true
kabochonEnabled=true

[Script-mousetiler]
something=1
`

func TestWriteKeepsTheRest(t *testing.T) {
	path := fakeConfig(t, sample)
	if !Bool("Plugins", "mousetilerEnabled", false) {
		t.Fatal("mousetiler should read as on")
	}
	if err := Write("Plugins", "mousetilerEnabled", "false", true); err != nil {
		t.Fatal(err)
	}
	if Bool("Plugins", "mousetilerEnabled", true) {
		t.Error("still on after writing false")
	}
	data, _ := os.ReadFile(path)
	for _, want := range []string{"mousetilerEnabled=false", "kabochonEnabled=true", "[Script-mousetiler]", "something=1"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("kwinrc lost %q:\n%s", want, data)
		}
	}
}

func TestMissingKeyIsTheDefault(t *testing.T) {
	fakeConfig(t, "[Plugins]\nkabochonEnabled=true\n")
	if Bool("Plugins", "mousetilerEnabled", false) {
		t.Error("a missing key should give the default")
	}
}

// the values that need KConfig's escapes come back as they were written:
// rules and binds span lines, colors start with #, regexes have \
func TestRoundTrip(t *testing.T) {
	fakeConfig(t, sample)
	values := []string{
		"3+SwipeHorizontal=view-scroll\n3+SwipeVertical=desktop-switch\n4+SwipeVertical=overview",
		"#7fc8ff80",
		`[{"class": "(org\\.kde\\.)?krunner", "tile": false}]`,
		" leading and trailing spaces ",
		"a=b; c[0]",
	}
	for i, v := range values {
		key := "k" + string(rune('a'+i))
		if err := Write("Script-kabochon", key, v, false); err != nil {
			t.Fatal(err)
		}
		if got, ok := Get("Script-kabochon", key); !ok || got != v {
			t.Errorf("%s: wrote %q, read %q (%v)", key, v, got, ok)
		}
	}
	if err := Delete("Script-kabochon", "ka"); err != nil {
		t.Fatal(err)
	}
	if _, ok := Get("Script-kabochon", "ka"); ok {
		t.Error("ka is still there after Delete")
	}
}

func TestBackupOnlyTheFirstTime(t *testing.T) {
	path := fakeConfig(t, sample)
	bak, err := Backup("test")
	if err != nil || bak != path+".test.bak" {
		t.Fatalf("backup: %q, %v", bak, err)
	}
	if err := Write("Plugins", "mousetilerEnabled", "false", true); err != nil {
		t.Fatal(err)
	}
	if _, err := Backup("test"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(bak)
	if string(data) != sample {
		t.Errorf("the backup should stay the kwinrc from before the first write, got:\n%s", data)
	}
}
