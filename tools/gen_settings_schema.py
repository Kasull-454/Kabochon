#!/usr/bin/env python3
"""Writes settings/schema.json, the list of settings that Kabochon's own settings window (settings/, made with libchiyuki)
builds its pages from.

    python3 tools/gen_settings_schema.py package/contents/config/main.xml > settings/schema.json   # from the repo root
    make settings-schema                                                                           # the same, main.xml included

Two sources, so that the window and the KCM page (config.ui) never disagree:
  - main.xml (made by src/generators/config from src/lib/config/definition.ts) gives each key's type, default and choices,
    exactly as KConfig and the script read them;
  - tools/gen_config_ui.py gives where the key goes (tab, group), its label, tooltip, unit and limits, the same as on the
    KCM page: its FIELDS, then section: "Tab/Group" in definition.ts, then the name rules (AUTO_TABS).
The shortcut keys (key1_*, key2_*) and the hidden ones are left out: the Shortcuts tab is not in the window yet.
"""
import json
import os
import re
import sys
import xml.etree.ElementTree as ET

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import gen_config_ui as g  # noqa: E402

KCFG = "{http://www.kde.org/standards/kcfg/1.0}"

# the custom editors that KabochonConfig.cpp puts in place of a text field (swapInEditor and swapInLineEditor), by key:
# the window shows the raw text for now and gets its own editors later
EDITOR_RE = re.compile(r'swapIn(?:Line)?Editor\(form, "(\w+)", \[\]\([^)]*\) \{\s*return (?:new )?Kabochon(\w+)::(\w+)')
EDITORS = {"AnimEditor": "animation", "GestureEditor": "gestures", "PointerEditor": "pointerBinds", "WindowRules": "windowRules",
           "Overrides": "overrides", "RuleEditors": None}
RULE_EDITORS = {"ClassListEditor": "classList", "ColumnWidthEditor": "columnWidths", "NameListEditor": "nameList"}


def read_main_xml(path):
    """{name: (type, default text, [choices])} in file order"""
    out = {}
    for entry in ET.parse(path).getroot().iter(KCFG + "entry"):
        default = entry.find(KCFG + "default")
        choices = [c.get("name") for c in entry.iter(KCFG + "choice")]
        out[entry.get("name")] = (entry.get("type"), default.text or "" if default is not None else "", choices)
    return out


def read_editors():
    src = open("effect-cpp/config/KabochonConfig.cpp", encoding="utf-8").read()
    out = {}
    for key, ns, cls in EDITOR_RE.findall(src):
        out[key] = EDITORS.get(ns) or RULE_EDITORS.get(cls, cls)
    return out


def widget(typ, key, o, editor):
    if editor:
        return "editor"
    if typ == "Bool":
        return "radio" if o.get("radio") else "switch"
    if typ in ("UInt", "Int", "Double"):
        return "number"
    if typ == "Enum":
        return "select"
    if re.search(r"Colors?$", key) and "Gradient" not in key:
        return "color"
    if o.get("lines"):
        return "textarea"
    return "text"


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    kcfg = read_main_xml(sys.argv[1])
    defs = {e["name"]: e for e in g.read_config_def()}
    editors = read_editors()
    placed = []  # (tab, group, key, label, tooltip, options) in page order
    used = set()
    for key, tab, group, label, tip, o in g.FIELDS:
        if key in defs:
            used.add(key)
            placed.append((tab, group, key, label, tip, o))
    for name, e in defs.items():
        if name in used or name in g.HIDDEN or name.startswith(("key1_", "key2_")):
            continue
        if e["section"]:
            tab, _, group = e["section"].partition("/")
            group = group or "More"
        else:
            tab, group = g.place_by_name(name), "More"
        placed.append((tab, group, name, g.humanize(name) if e["type"] != "Bool" else "", e["comment"], {}))

    tabs = []
    for tab in g.TABS:
        rows = [p for p in placed if p[0] == tab]
        if not rows:
            continue
        groups = {}
        for _, group, key, label, tip, o in rows:
            if key not in kcfg:
                sys.exit(f"{key} is in definition.ts but not in {sys.argv[1]}: build main.xml again")
            typ, default, choices = kcfg[key]
            setting = {"key": key, "type": typ, "default": default, "widget": widget(typ, key, o, editors.get(key)),
                       "label": label, "text": o.get("label_text") or (g.humanize(key) if typ == "Bool" else "")}
            if tip:
                setting["tooltip"] = tip
            if choices:
                labels = o.get("labels") or [g.humanize(c) if c.islower() else c for c in choices]
                setting["choices"] = [{"value": c, "label": l[:1].upper() + l[1:]} for c, l in zip(choices, labels)]
            if typ in ("UInt", "Int", "Double"):
                setting["min"] = o.get("lo", 0.0 if typ == "Double" else 0)
                setting["max"] = o.get("hi", 1000.0 if typ == "Double" else 9999)
                setting["step"] = o.get("step", 0.1 if typ == "Double" else 1)
                if o.get("special"):
                    setting["special"] = o["special"]
                suffix = o.get("suffix", g.guess_suffix(key))
                if suffix:
                    setting["suffix"] = suffix
            for opt in ("placeholder", "lines", "mono"):
                if o.get(opt):
                    setting[opt] = o[opt]
            if key in editors:
                setting["editor"] = editors[key]
            if key in g.EFFECT_ONLY:
                setting["effectOnly"] = True
            groups.setdefault(group, []).append(setting)
        tabs.append({"title": tab, "groups": [
            dict({"title": t, "settings": s}, **({"note": g.NOTES[(tab, t)]} if (tab, t) in g.NOTES else {}))
            for t, s in groups.items()]})
    json.dump({"group": "Script-kabochon", "file": "kwinrc", "tabs": tabs}, sys.stdout, indent=1, ensure_ascii=False)
    sys.stdout.write("\n")


if __name__ == "__main__":
    main()
