module github.com/Kasull-454/Kabochon/settings

go 1.27.3

require (
	github.com/Kasull-454/libchiyuki v0.0.0
	github.com/egoist/mygo v0.7.3
	github.com/godbus/dbus/v5 v5.2.2
)

require (
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.59.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

// the local checkout, while libchiyuki has no tagged release to pin
replace github.com/Kasull-454/libchiyuki => ../../libchiyuki
