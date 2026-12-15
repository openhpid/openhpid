#!/bin/sh
# Build docs.openhpid.org into site-docs/public/: Hugo renders, then Pagefind indexes the result for search.
# Cloudflare Pages runs this as the build command (set HUGO_VERSION there to the version below); `just docs` runs
# it locally. Pagefind runs from PATH if installed, otherwise from npm at a pinned version.
set -eu
cd "$(dirname "$0")"
hugo_version=0.172.2
case "$(hugo version)" in
*"v$hugo_version-"*) ;;
*) echo "build.sh: needs Hugo $hugo_version, found: $(hugo version)" >&2; exit 1 ;;
esac
hugo --minify --cleanDestinationDir
mkdir -p public/.well-known
cp ../theme/security.txt public/.well-known/security.txt
if command -v pagefind >/dev/null; then
  pagefind --site public
else
  npx -y pagefind@1.6.0 --site public
fi
