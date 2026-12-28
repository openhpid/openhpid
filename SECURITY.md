# Security

Report a vulnerability privately through GitHub: [report a vulnerability](https://github.com/openhpid/openhpid/security/advisories/new).
Please do not open a public issue for one.

In scope:

- **The resolver** at `id.openhpid.org`: a link that redirects anywhere other than the forge page of the repository and
  commit it names, or that the page reads differently from the conformance vectors.
- **The link format and the `link` package**: input that parses to a different design than it names.
- **The three sites and the domain**: their headers, hosting and DNS, and anything that would let someone else serve
  `openhpid.org` or a subdomain.
- **The QR mark tools** (`internal/mark`, `cmd/mark`): a mark that encodes something other than the link given.

A printed link names `id.openhpid.org`, so a problem with the domain or the resolver reaches every board that carries
one. Each site serves `/.well-known/security.txt` pointing here.
