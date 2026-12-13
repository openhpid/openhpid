// OpenHPID resolver logic (docs/design-v1.md, decisions 10 and 13). Pure functions: no DOM, no network.
//
// A link carries the design in two IEC 61406-2 parameters:
//   .1P = <forge path>[!<board>]      e.g. github.com/feastorg/Slice_RLAY
//   .2P = <revision>[!<commit>]       e.g. G3-r1!23206aad51dd68467d18d4918cc16e40a11d7dee
// Each value is split at its last "!".

// Forges whose commit and repo URLs are known. Only their commit pages are redirected to; any other host,
// and a link with no commit, gets a page. `shape` checks that the path is a repository and not another route
// on the forge: GitHub and Codeberg repos are exactly owner/repo; GitLab nests groups, and no GitLab path
// segment starts with "-", which rules out its "/-/" routes. No segment on any of the three starts with "-".
const NO_DASH = (segs) => segs.every((x) => !x.startsWith("-"));
const OWNER_REPO = (segs) => segs.length === 2 && NO_DASH(segs);
export const FORGES = {
  "github.com": {
    shape: OWNER_REPO,
    repo: (p) => `https://github.com/${p}`,
    commit: (p, c) => `https://github.com/${p}/commit/${c}`,
  },
  "gitlab.com": {
    shape: (segs) => segs.length >= 2 && NO_DASH(segs),
    repo: (p) => `https://gitlab.com/${p}`,
    commit: (p, c) => `https://gitlab.com/${p}/-/commit/${c}`,
  },
  "codeberg.org": {
    shape: OWNER_REPO,
    repo: (p) => `https://codeberg.org/${p}`,
    commit: (p, c) => `https://codeberg.org/${p}/commit/${c}`,
  },
};

const COMMIT = /^[0-9a-f]{7,40}$/;
const HOST = /^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+(:[0-9]{1,5})?$/;
const SEGMENT = /^[A-Za-z0-9._-]+$/;
const FIELD = /^[A-Za-z0-9._-]+$/;

function splitLast(value) {
  const i = value.lastIndexOf("!");
  return i < 0 ? [value, ""] : [value.slice(0, i), value.slice(i + 1)];
}

// The first value of a parameter, taken from the raw query so that "+" is not turned into a space:
// the stamp writes no "+", and a "+" that arrives anyway is an error, not a space.
function param(query, name) {
  for (const part of query.replace(/^\?/, "").split("&")) {
    const eq = part.indexOf("=");
    const key = eq < 0 ? part : part.slice(0, eq);
    if (key === name) {
      try {
        return decodeURIComponent(eq < 0 ? "" : part.slice(eq + 1));
      } catch {
        return null;
      }
    }
  }
  return undefined;
}

// Parse a link's query string. Returns { ok: true, host, path, board, revision, commit } or { ok: false, error }.
export function parseQuery(query) {
  const p1 = param(query, ".1P");
  const p2 = param(query, ".2P");
  if (p1 === undefined) return { ok: false, error: "The link has no .1P (repository) parameter." };
  if (p1 === null || p2 === null) return { ok: false, error: "The link has a malformed escape (%)." };
  return parseFields(p1, p2 ?? "");
}

// Parse the two values. Shared by links and the typed text block.
export function parseFields(p1, p2) {
  const [repo, board] = splitLast(p1);
  const parts = repo.split("/");
  const host = (parts.shift() || "").toLowerCase();
  if (!HOST.test(host)) return { ok: false, error: `"${parts.length ? host : repo}" is not a forge host name.` };
  if (parts.length < 2 || !parts.every((s) => SEGMENT.test(s) && s !== "." && s !== "..")) {
    return { ok: false, error: "The repository path must be host/owner/repo, with letters, digits, '.', '_' or '-'." };
  }
  if (FORGES[host] && !FORGES[host].shape(parts)) {
    return { ok: false, error: `"${host}/${parts.join("/")}" is not a repository path on ${host}.` };
  }
  if (board && !FIELD.test(board)) return { ok: false, error: "The board name has characters outside A-Z a-z 0-9 . _ -." };
  const [revision, commit] = splitLast(p2);
  if (revision && !FIELD.test(revision)) {
    return { ok: false, error: "The revision has characters outside A-Z a-z 0-9 . _ -." };
  }
  if (commit && !COMMIT.test(commit)) return { ok: false, error: "The commit must be 7 to 40 lowercase hex characters." };
  return { ok: true, host, path: parts.join("/"), board, revision, commit };
}

// The text block printed on a board: "<forge path>[ <board>] <revision...> <commit>[+dirty]", e.g.
// "github.com/feastorg/Slice_RLAY G3 r1 3049e3c". The first word is the path. The last word is the commit only
// when a revision comes before it, so "path 20261213" is a revision. A board is not told apart from a
// multi-word revision, so it is folded into the revision. "+dirty" marks a build from uncommitted changes.
export function parseTextBlock(text) {
  const words = text.trim().split(/\s+/).filter(Boolean);
  if (!words.length) return { ok: false, error: "Type the line printed on the board." };
  const path = words[0]
    .replace(/^https?:\/\//, "")
    .replace(/\/+$/, "")
    .replace(/\.git$/, "");
  const last = words[words.length - 1].toLowerCase();
  const dirty = last.endsWith("+dirty");
  const sha = dirty ? last.slice(0, -"+dirty".length) : last;
  const hasCommit = words.length >= 3 && COMMIT.test(sha);
  const rev = words
    .slice(1, hasCommit ? -1 : undefined)
    .join("-")
    .replace(/[^A-Za-z0-9._-]/g, "-");
  const r = parseFields(path, hasCommit ? `${rev}!${sha}` : rev);
  return r.ok && hasCommit && dirty ? { ...r, dirty: true } : r;
}

// Where a parsed link leads. Returns { redirect, links }: redirect is a URL only for a commit on a known
// forge.
export function target(r) {
  const forge = FORGES[r.host];
  const swh = r.commit && r.commit.length === 40 ? `https://archive.softwareheritage.org/swh:1:rev:${r.commit}` : null;
  const swhSearch = `https://archive.softwareheritage.org/browse/search/?q=${encodeURIComponent(`${r.host}/${r.path}`)}`;
  if (forge) {
    const url = r.commit ? forge.commit(r.path, r.commit) : forge.repo(r.path);
    return { redirect: r.commit ? url : null, links: { forge: url, repo: forge.repo(r.path), swh, swhSearch } };
  }
  return { redirect: null, links: { forge: null, repo: `https://${r.host}/${r.path}`, swh, swhSearch } };
}

// The link for a parsed design: the inverse of parseQuery.
export function linkFor(r) {
  const p1 = r.board ? `${r.host}/${r.path}!${r.board}` : `${r.host}/${r.path}`;
  const p2 = r.commit ? `${r.revision}!${r.commit}` : r.revision;
  return `https://id.openhpid.org/?.1P=${p1}&.2P=${p2}`;
}
