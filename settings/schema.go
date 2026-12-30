package main

import (
	_ "embed"
	"encoding/json"
)

// schema.json is made by tools/gen_settings_schema.py (make settings-schema)
// from src/lib/config/definition.ts and tools/gen_config_ui.py, the same
// sources as the KCM page: do not edit it by hand.
//
//go:embed schema.json
var schemaJSON []byte

// Schema is every setting the window shows, by tab and group.
type Schema struct {
	// Group and File are where the values live: [Script-kabochon] in kwinrc.
	Group string `json:"group"`
	File  string `json:"file"`
	Tabs  []Tab  `json:"tabs"`
}

type Tab struct {
	Title  string  `json:"title"`
	Groups []Group `json:"groups"`
}

type Group struct {
	Title    string    `json:"title"`
	Note     string    `json:"note,omitempty"`
	Settings []Setting `json:"settings"`
}

// Setting is one key of [Script-kabochon].
type Setting struct {
	Key string `json:"key"`
	// Type is KConfig's: Bool, UInt, Int, Double, Enum, String.
	Type string `json:"type"`
	// Default is the value as kwinrc would hold it.
	Default string `json:"default"`
	// Widget is switch, radio, number, select, color, text, textarea or
	// editor (a custom editor of the KCM page; raw text here for now).
	Widget string `json:"widget"`
	// Label is the row's; Text a switch's or a radio's own.
	Label   string   `json:"label"`
	Text    string   `json:"text"`
	Tooltip string   `json:"tooltip,omitempty"`
	Choices []Choice `json:"choices,omitempty"`
	// Min, Max and Step bound a number; Special is shown at Min.
	Min     float64 `json:"min,omitempty"`
	Max     float64 `json:"max,omitempty"`
	Step    float64 `json:"step,omitempty"`
	Special string  `json:"special,omitempty"`
	Suffix  string  `json:"suffix,omitempty"`

	Placeholder string `json:"placeholder,omitempty"`
	Lines       int    `json:"lines,omitempty"`
	Editor      string `json:"editor,omitempty"`
	// EffectOnly does nothing without the compiled effects.
	EffectOnly bool `json:"effectOnly,omitempty"`
}

type Choice struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func loadSchema(data []byte) (*Schema, error) {
	s := &Schema{}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, err
	}
	return s, nil
}
