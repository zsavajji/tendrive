#!/usr/bin/env python3
# Inside a ListItemComponent, Cascades gives ListItem.view (and the rest of ListItem) only to the root
# node of the item visual: `child.ListItem.view` is null on the phone, and the handler fails at run time
# (a row's switch did nothing in 0.1.0.9 to 0.1.0.15). Each `<id>.ListItem.` must use the root's id.
# Usage: check-listitem-root.py FILE.qml...   Exit 1 on a finding.
import re
import sys


def blocks(text):
    """Yield the text of each ListItemComponent { ... } block."""
    for m in re.finditer(r'\bListItemComponent\s*\{', text):
        depth, i = 0, m.end() - 1
        while i < len(text):
            depth += {'{': 1, '}': -1}.get(text[i], 0)
            if depth == 0:
                yield text[m.end():i]
                break
            i += 1


bad = 0
for path in sys.argv[1:]:
    text = open(path, encoding='utf-8').read()
    for block in blocks(text):
        # The root visual: the first element opened in the block; its id is the first `id:` at depth 1.
        root_id, depth = None, 0
        for line in block.splitlines():
            if depth == 1 and root_id is None:
                m = re.match(r'\s*id:\s*(\w+)', line)
                if m:
                    root_id = m.group(1)
            depth += line.count('{') - line.count('}')
        for m in re.finditer(r'\b(\w+)\.ListItem\.', block):
            if m.group(1) != root_id:
                print(f'{path}: {m.group(1)}.ListItem used; only the item root ({root_id}) has ListItem')
                bad = 1
sys.exit(bad)
