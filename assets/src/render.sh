#!/bin/sh
# render.sh in.svg out.png W H
d=$(mktemp -d)
cat > "$d/p.html" <<H
<html><body style="margin:0;overflow:hidden"><img src="file://$(realpath "$1")" width="$3" height="$4"></body></html>
H
chromium --headless --disable-gpu --hide-scrollbars --user-data-dir="$d/u" --window-size="$3,$4" --screenshot="$2" "file://$d/p.html" >/dev/null 2>&1
rm -rf "$d"
