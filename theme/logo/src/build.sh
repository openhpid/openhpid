#!/bin/sh
# Rebuild the shipped logo SVGs in theme/logo/: logo.py writes them with live text into a temporary folder, and
# Inkscape (with the IBM Plex Mono font installed) converts the text to paths so each SVG stands alone. Not part of
# any site build: run it by hand after changing logo.py, then review the diff.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
python3 -I "$here/logo.py" "$tmp"
for name in icon-dash ohpid-accent wordmark-dark wordmark-light; do
  inkscape "$tmp/$name.svg" --export-text-to-path --export-plain-svg --export-filename="$here/../$name.svg"
done
echo "wrote theme/logo/{icon-dash,ohpid-accent,wordmark-dark,wordmark-light}.svg; live-text versions in $tmp"
