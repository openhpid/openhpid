// The resolver page. It loads the OpenHPID link package, compiled from Go to WebAssembly (cmd/resolver-wasm), and
// renders what it returns. Every rule (parsing, checks, where a link leads) is decided in Go; this file only draws.

const $ = (id) => document.getElementById(id);

function row(dl, label, value) {
  if (!value) return;
  const dt = document.createElement("dt");
  dt.textContent = label;
  const dd = document.createElement("dd");
  dd.textContent = value;
  dl.append(dt, dd);
}

function link(ul, label, href) {
  if (!href) return;
  const li = document.createElement("li");
  const a = document.createElement("a");
  a.href = href;
  a.textContent = label;
  a.rel = "noreferrer";
  li.append(a);
  ul.append(li);
}

function show(r, redirectNow) {
  const dl = $("fields");
  const ul = $("links");
  dl.replaceChildren();
  ul.replaceChildren();
  if (!r.ok) {
    $("title").textContent = "This link could not be read";
    $("status").textContent = r.error;
    $("status").className = "bad";
    dl.hidden = ul.hidden = true;
    return;
  }
  row(dl, "Repository", `${r.host}/${r.path}`);
  row(dl, "Board", r.board);
  row(dl, "Revision", r.revision);
  row(dl, "Commit", r.commit ? (r.dirty ? `${r.commit} (built with uncommitted changes)` : r.commit) : "none given");
  if (r.links.forge) link(ul, r.commit ? (r.board ? "The board's folder at the commit on its forge" : "The commit on its forge") : "The repository on its forge", r.links.forge);
  // An unknown forge has no known commit URL: link the repository's address as given, and say so.
  else link(ul, "The repository at the address given (not checked)", r.links.repo);
  if (r.links.forge) link(ul, "The repository", r.links.repo);
  link(ul, "The commit in Software Heritage's archive", r.links.swh);
  link(ul, "The repository in Software Heritage's archive", r.links.swhSearch);
  dl.hidden = ul.hidden = false;
  $("title").textContent = r.commit ? "Design found" : "Repository found";
  $("status").className = "soft";
  if (r.redirect && redirectNow) {
    $("status").textContent = "Opening it on its forge…";
    location.replace(r.redirect);
  } else if (r.redirect) {
    $("status").textContent = "Open it on its forge below.";
  } else if (r.links.forge) {
    $("status").textContent = "No commit was given, so this is the repository, not a particular design. Open it below.";
  } else {
    $("status").textContent = `${r.host} is not a forge this resolver knows, so it is not opened automatically. Check the link before following it.`;
  }
}

async function load() {
  const go = new globalThis.Go();
  const res = await fetch("resolver.wasm");
  if (!res.ok) throw new Error(`resolver.wasm could not be loaded (HTTP ${res.status})`);
  // Streaming compilation needs the application/wasm type; a host that serves another compiles from the bytes.
  const streamable = (res.headers.get("content-type") || "").startsWith("application/wasm");
  const module = streamable
    ? await WebAssembly.instantiateStreaming(res, go.importObject)
    : await WebAssembly.instantiate(await res.arrayBuffer(), go.importObject);
  go.run(module.instance);
  if (!globalThis.openhpid) throw new Error("the resolver module did not start");
  return globalThis.openhpid;
}

// Without the module, show the link's raw values as text, unchecked, so a printed link still names its design.
function showRaw(error) {
  $("title").textContent = "The resolver could not start";
  $("status").textContent = `${error.message}. The link's values are shown as written, unchecked and not opened.`;
  $("status").className = "bad";
  // Keys are compared as written, as the Go parser does, so "%2E1P" is not read as ".1P".
  const raw = (name) => {
    for (const part of location.search.replace(/^\?/, "").split("&")) {
      const eq = part.indexOf("=");
      if ((eq < 0 ? part : part.slice(0, eq)) !== name) continue;
      const value = eq < 0 ? "" : part.slice(eq + 1);
      try {
        return decodeURIComponent(value);
      } catch {
        return value;
      }
    }
    return null;
  };
  const dl = $("fields");
  dl.replaceChildren();
  row(dl, "Repository (.1P)", raw(".1P"));
  row(dl, "Revision and commit (.2P)", raw(".2P"));
  dl.hidden = !dl.childElementCount;
  $("links").hidden = true;
}

let api;
try {
  if (location.search) $("status").textContent = "Reading the link…";
  api = await load();
} catch (e) {
  showRaw(e);
}

if (api) {
  if (location.search) show(api.parseQuery(location.search), true);
  else $("status").textContent = "Finds the design a board was made from: its repository and commit.";
  $("lookup").addEventListener("submit", (e) => {
    e.preventDefault();
    const r = api.parseTextBlock($("text").value);
    show(r, false);
    // A dirty stamp is not shown as a link: the link has no place for "dirty" and would read as a clean commit.
    if (r.ok && !r.dirty) history.replaceState(null, "", r.link.replace(api.base, location.pathname));
  });
}
