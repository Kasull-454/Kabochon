package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo/ui"
)

// The app's icon is Kabochon's (assets/icons): the Moissanite gem with
// niri's columns and the cabochon in it. These are copies of
// assets/icons/png/icon-128.png and icon-light-128.png, since go:embed
// cannot reach outside the module; TestIconsMatchAssets keeps them equal.
// The launcher's icon is installed from assets/icons/png by install.sh.

//go:embed icons/kabochon-settings-128.png
var iconDark []byte

//go:embed icons/kabochon-settings-light-128.png
var iconLight []byte

// logoSize is the logo's size at the top of the sidebar, in DIPs.
const logoSize = 24

// logos are the two icons, decoded once: the dark one (Chiyuki's usual)
// on a dark color scheme, the light one on a light scheme.
type logos struct{ dark, light ui.ImageSource }

func loadLogos() logos {
	var l logos
	var err error
	if l.dark, err = ui.DecodeImage(iconDark); err != nil {
		log.Printf("icon: %v", err)
	}
	if l.light, err = ui.DecodeImage(iconLight); err != nil {
		log.Printf("icon: %v", err)
	}
	return l
}

// forScheme is the logo for a dark or a light color scheme.
func (l logos) forScheme(dark bool) ui.ImageSource {
	if dark || l.light == nil {
		return l.dark
	}
	return l.light
}
