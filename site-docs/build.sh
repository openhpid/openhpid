#!/bin/sh
# Build docs.openhpid.org into site-docs/public/: Hugo renders, then Pagefind indexes the result for search.
# Cloudflare Pages runs this as the build command, with HUGO_VERSION pinned to the version apps/hugo installs
# locally; `just docs` runs it locally. Pagefind runs from PATH if installed, otherwise from npm at a pinned version.
set -eu
cd "$(dirname "$0")"
hugo --minify --cleanDestinationDir
if command -v pagefind >/dev/null; then
  pagefind --site public
else
  npx -y pagefind@1.6.0 --site public
fi
