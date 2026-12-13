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
  link(ul, r.commit ? "The commit on its forge" : "The repository on its forge", r.links.forge || r.links.repo);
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
  let module;
  try {
    module = await WebAssembly.instantiateStreaming(fetch("resolver.wasm"), go.importObject);
  } catch {
    // A host that does not serve application/wasm cannot stream; compile from the bytes instead.
    const res = await fetch("resolver.wasm");
    module = await WebAssembly.instantiate(await res.arrayBuffer(), go.importObject);
  }
  go.run(module.instance);
  if (!globalThis.openhpid) throw new Error("the resolver module did not start");
  return globalThis.openhpid;
}

let api;
try {
  if (location.search) $("status").textContent = "Reading the link…";
  api = await load();
} catch (e) {
  $("title").textContent = "The resolver could not start";
  $("status").textContent = `${e.message}. The link's .1P parameter names the repository and .2P the revision and commit.`;
  $("status").className = "bad";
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
