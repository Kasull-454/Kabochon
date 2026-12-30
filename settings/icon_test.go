package main

import (
	"bytes"
	"os"
	"testing"
)

// the embedded icons are copies of assets/icons/png: a new icon there
// needs  cp assets/icons/png/icon{,-light}-128.png  here too
func TestIconsMatchAssets(t *testing.T) {
	for embedded, asset := range map[*[]byte]string{&iconDark: "../assets/icons/png/icon-128.png", &iconLight: "../assets/icons/png/icon-light-128.png"} {
		want, err := os.ReadFile(asset)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(*embedded, want) {
			t.Errorf("settings/icons differs from %s: copy it again", asset)
		}
	}
}

// install.sh puts these sizes in the menu's icon theme
func TestLauncherIconSizesExist(t *testing.T) {
	for _, n := range []string{"16", "24", "32", "48", "64", "128", "256", "512", "1024"} {
		if _, err := os.Stat("../assets/icons/png/icon-" + n + ".png"); err != nil {
			t.Errorf("assets/icons/png/icon-%s.png: %v", n, err)
		}
	}
}

func TestLogoFollowsTheScheme(t *testing.T) {
	l := loadLogos()
	if l.dark == nil || l.light == nil {
		t.Fatal("an icon does not decode")
	}
	if l.forScheme(true) != l.dark || l.forScheme(false) != l.light {
		t.Error("dark scheme: dark icon; light scheme: light icon")
	}
}

func TestSidebarHasTheLogo(t *testing.T) {
	schema := testSchema(t)
	k := &fakeKwinrc{values: map[string]string{}}
	a := newSettingsApp(schema, k.store(schema))
	if a.app.Sidebar.LogoImage == nil || a.app.Sidebar.LogoSize != logoSize {
		t.Errorf("sidebar logo %v size %v", a.app.Sidebar.LogoImage, a.app.Sidebar.LogoSize)
	}
}
