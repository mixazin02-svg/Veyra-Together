#!/usr/bin/env python3
"""Build studio/source/web/i18n.js from engine.js and en.json.

en.json maps Russian panel strings (exact texts and fragments of joined
strings) to English. Run after changing either file; --check fails when the
generated file is stale.
"""
import json, pathlib, sys

here = pathlib.Path(__file__).resolve().parent
out = here.parent / 'source' / 'web' / 'i18n.js'
words = json.loads((here / 'en.json').read_text(encoding='utf-8'))
text = (here / 'engine.js').read_text(encoding='utf-8').replace('__DICT__', json.dumps(words, ensure_ascii=False, indent=0, sort_keys=True))
if '--check' in sys.argv:
    if not out.exists() or out.read_text(encoding='utf-8') != text:
        sys.exit('web/i18n.js is stale: run studio/i18n/build.py')
    print('i18n.js is current,', len(words), 'strings')
else:
    out.write_text(text, encoding='utf-8')
    print('wrote', out, len(words), 'strings')
