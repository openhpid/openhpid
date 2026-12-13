// Runs the built resolver WebAssembly against testdata/conformance/links.json, so the artifact the page loads is
// checked, not only the Go source. Usage (see the justfile): node cmd/resolver-wasm/conformance_test.mjs <resolver.wasm>
import { readFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { join } from "node:path";

const goroot = execFileSync("go", ["env", "GOROOT"]).toString().trim();
await import(join(goroot, "lib", "wasm", "wasm_exec.js"));

const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(readFileSync(process.argv[2]), go.importObject);
go.run(instance);
const api = globalThis.openhpid;
if (!api) throw new Error("the WebAssembly module did not set globalThis.openhpid");

const { vectors } = JSON.parse(readFileSync(new URL("../../testdata/conformance/links.json", import.meta.url)));
let failed = 0;
let ran = 0;
for (const v of vectors) {
  if (v.kind === "fields") continue; // only exposed to Go callers
  ran++;
  const got = v.kind === "query" ? api.parseQuery(v.input) : api.parseTextBlock(v.input);
  const w = v.want;
  const want = w.ok
    ? {
        ok: true, error: "", host: w.host, path: w.path, board: w.board, revision: w.revision, commit: w.commit,
        dirty: w.dirty, redirect: w.redirect, link: w.link,
        links: { forge: w.links.forge, repo: w.links.repo, swh: w.links.swh, swhSearch: w.links.swh_search },
      }
    : { ok: false, error: w.error };
  const pick = w.ok ? got : { ok: got.ok, error: got.error };
  const norm = (o) => JSON.stringify(o, Object.keys(o).sort());
  if (JSON.stringify(sortDeep(pick)) !== JSON.stringify(sortDeep(want))) {
    failed++;
    console.error(`FAIL ${v.kind} ${JSON.stringify(v.input)}\n  got  ${norm(pick)}\n  want ${norm(want)}`);
  }
}

function sortDeep(o) {
  if (o === null || typeof o !== "object") return o;
  return Object.fromEntries(Object.keys(o).sort().map((k) => [k, sortDeep(o[k])]));
}

console.log(`${ran - failed}/${ran} vectors pass in the WebAssembly build`);
process.exit(failed ? 1 : 0);
