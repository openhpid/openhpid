# openhpid

The **Open Hardware Provenance Identifier** (OpenHPID) is a mark on an open-hardware board that leads to the exact design it was made from: the repository and commit, the fabrication outputs and the BOM. v1 covers the design identity and its resolution; per-unit identity is reserved for later. See [docs/design-v1.md](docs/design-v1.md).

## Layout

- `docs/`: the design (`design-v1.md`), notes from projects that implement it (`adopters/`), how the sites are
  built and served (`sites.md`), and how a release is made and where it names the version (`releasing.md`).
- `link/`: the Go reference implementation of OpenHPID links. Parsing, checks and building in one package.
- `testdata/conformance/`: cases any implementation must reproduce.
- `cmd/resolver-wasm/`: the `link` package compiled to WebAssembly for the resolver page.
- `resolver/`: the resolver page served at `id.openhpid.org`.
- `theme/`: the stylesheet, logo and `security.txt` shared by the three sites.
- `web/`: the openhpid.org page (`just web`).
- `site-docs/`: docs.openhpid.org, a Hugo site that renders the spec from `docs/` (`just docs`).
- `internal/mark/`: the QR mark: mask-selecting QR encoding and the IEC 61406-2 bevelled frame, shared by the
  tools below.
- `cmd/mark/`: writes the mark for a link as SVG (`go run ./cmd/mark '<link>'`).
- `cmd/coupon/`: writes Gerber files for a QR test coupon (`just coupon`), to measure which module size and
  polarity a fab's silkscreen holds.

`just check` and `just test` run what CI runs, plus golangci-lint when it is installed. `refs/` is ignored, for local reference documents that are not ours to publish.

## License

The specification and other documentation are licensed under [CC BY 4.0](LICENSE-CC-BY-4.0). Code and configuration (the resolver, tooling and snippets) are licensed under [MIT](LICENSE-MIT).
