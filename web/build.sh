#!/bin/sh
# Assemble openhpid.org into _out/: the page, its headers and mark, with the shared theme and icon from the same
# commit. Cloudflare Pages runs this as the build command; `just web` runs it locally.
set -eu
cd "$(dirname "$0")/.."
mkdir -p _out
cp web/index.html web/404.html web/_headers web/mark.svg _out/
cp theme/theme.css _out/theme.css
cp theme/logo/icon-dash.svg _out/icon.svg
mkdir -p _out/.well-known
cp theme/security.txt _out/.well-known/security.txt
