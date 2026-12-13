// The resolver page: reads the link, shows what it names, and opens the commit on a known forge.
import { linkFor, parseQuery, parseTextBlock, target } from "./resolve.mjs";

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
  const t = target(r);
  row(dl, "Repository", `${r.host}/${r.path}`);
  row(dl, "Board", r.board);
  row(dl, "Revision", r.revision);
  row(dl, "Commit", r.commit ? (r.dirty ? `${r.commit} (built with uncommitted changes)` : r.commit) : "none given");
  link(ul, r.commit ? "The commit on its forge" : "The repository on its forge", t.links.forge || t.links.repo);
  if (t.links.forge) link(ul, "The repository", t.links.repo);
  link(ul, "The commit in Software Heritage's archive", t.links.swh);
  link(ul, "The repository in Software Heritage's archive", t.links.swhSearch);
  dl.hidden = ul.hidden = false;
  $("title").textContent = r.commit ? "Design found" : "Repository found";
  $("status").className = "soft";
  if (t.redirect && redirectNow) {
    $("status").textContent = "Opening it on its forge…";
    location.replace(t.redirect);
  } else if (t.redirect) {
    $("status").textContent = "Open it on its forge below.";
  } else if (t.links.forge) {
    $("status").textContent = "No commit was given, so this is the repository, not a particular design. Open it below.";
  } else {
    $("status").textContent = `${r.host} is not a forge this resolver knows, so it is not opened automatically. Check the link before following it.`;
  }
}

if (location.search) show(parseQuery(location.search), true);

$("lookup").addEventListener("submit", (e) => {
  e.preventDefault();
  const r = parseTextBlock($("text").value);
  show(r, false);
  // A dirty stamp is not shown as a link: the link has no place for "dirty" and would read as a clean commit.
  if (r.ok && !r.dirty) history.replaceState(null, "", linkFor(r).replace("https://id.openhpid.org/", location.pathname));
});
