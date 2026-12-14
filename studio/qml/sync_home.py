"""Build HomePage.qml's Together hub from TogetherHome.qml.

Veyra's qml/Veyra folder has no room for a new type (a TogetherHome type is
"not a type" there), so the hub lives inline in HomePage.qml. TogetherHome.qml
is the file to edit; this script copies its body into HomePage.qml.
  python studio/qml/sync_home.py          rewrite HomePage.qml
  python studio/qml/sync_home.py --check  fail when HomePage.qml is stale
"""
import sys
from pathlib import Path

here = Path(__file__).resolve().parent / 'Veyra'
MARK = '    // [data-in] entrance order from pages-a.js (the source cards rise'
HEAD = '''    Rectangle {
        property var vyTogether: root.vyTogether
        property var vyView: root.vyView
        anchors.fill: parent
        visible: root.together && !root.originalMenu
        onPage: route => root.requestPage(route)
        onClassic: root.originalMenu = true
'''


def block_end(text, start):
    depth, i, quote = 0, start, None
    while i < len(text):
        c = text[i]
        if quote:
            if c == '\\':
                i += 1
            elif c == quote:
                quote = None
        elif c in '"\'':
            quote = c
        elif text.startswith('//', i):
            i = text.index('\n', i)
            continue
        elif c == '{':
            depth += 1
        elif c == '}':
            depth -= 1
            if depth == 0:
                return i
        i += 1
    raise SystemExit('unbalanced braces')


def build():
    page = (here / 'HomePage.qml').read_text(encoding='utf-8')
    home = (here / 'TogetherHome.qml').read_text(encoding='utf-8')
    root = home.index('\nRectangle {') + 1
    body = home[home.index('\n', root) + 1:block_end(home, root)]
    lines = [l for l in body.split('\n') if l.strip() not in ('property var vyTogether: null', 'property var vyView: null')]
    inner = '\n'.join(('    ' + l) if l.strip() else '' for l in lines).rstrip() + '\n'
    start = page.index(MARK)
    first = page.index('Rectangle {', start)
    end = block_end(page, first)
    comment = page[start:page.index('\n', start) + 1]
    return page[:start] + comment + HEAD + inner + '    }' + page[end + 1:]


if __name__ == '__main__':
    out = build()
    path = here / 'HomePage.qml'
    if '--check' in sys.argv:
        if path.read_text(encoding='utf-8') != out:
            raise SystemExit('HomePage.qml is stale: run python studio/qml/sync_home.py')
        print('HomePage.qml matches TogetherHome.qml')
    else:
        path.write_text(out, encoding='utf-8', newline='\n')
        print('HomePage.qml rebuilt')
