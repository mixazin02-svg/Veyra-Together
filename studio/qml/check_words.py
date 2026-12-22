#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-only
"""The English of the Together screens (together/words.js) against the screens.

Every Russian text inside tr("...") of the QML files, the names of the side
menu and the texts VeyraLink sends (GO below) must have a pair. Without
arguments prints what is missing and what nobody uses; --check only fails on
a missing pair (CI).
"""
import json
import pathlib
import re
import sys

here = pathlib.Path(__file__).resolve().parent / "Veyra" / "together"
source = here.parents[2] / "source"
# files whose texts go straight to the screen
GO = ["precheck.go", "report.go", "summary.go", "nethealth.go"]
russian = re.compile("[а-яА-ЯёЁ]")

raw = (here / "words.js").read_text(encoding="utf-8")
words = json.loads(raw[raw.index("{"):])
shell = (here / "Shell.qml").read_text(encoding="utf-8")

need, seen = set(), ""
for path in sorted(here.glob("*.qml")):
    text = path.read_text(encoding="utf-8")
    seen += text
    need |= set(re.findall(r'\btr\("((?:[^"\\]|\\.)*)"\)', text))
    # units given to hub.num(value, " мс")
    need |= set(re.findall(r'hub\.num\([^)]*?, "([^"]*)"', text))
menu = re.search(r"readonly property var sections: \[(.*?)\]\n(.*?)\n", shell, re.S)
need |= set(re.findall(r't: "([^"]*)"', menu.group(1))) | set(re.findall(r'"([^"]*)"', menu.group(2)))
for name in GO:
    text = re.sub(r"//.*", "", (source / name).read_text(encoding="utf-8"))
    for item in re.findall(r'"((?:[^"\\]|\\.)*)"', text):
        if not re.search(r"%[a-z.\d]", item): # built with numbers: trGo() in Shell.qml
            need.add(json.loads('"' + item + '"'))

missing = sorted(k for k in need if russian.search(k) and k not in words)
for item in missing:
    print("no English:", json.dumps(item, ensure_ascii=False))
if "--check" not in sys.argv:
    go = "".join(p.read_text(encoding="utf-8") for p in source.glob("*.go"))
    for item in words:
        if item not in need and item not in go and json.dumps(item, ensure_ascii=False)[1:-1] not in go + seen:
            print("not used:", json.dumps(item, ensure_ascii=False))
print(len(words), "pairs,", len(missing), "missing")
sys.exit(1 if missing else 0)
