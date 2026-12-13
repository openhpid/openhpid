// Tests for resolve.mjs. Run: node --test resolver/resolve.test.mjs
import assert from "node:assert/strict";
import { test } from "node:test";
import { linkFor, parseFields, parseQuery, parseTextBlock, target } from "./resolve.mjs";

const SHA = "1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d";

test("the example link resolves to the GitHub commit", () => {
  const r = parseQuery(`?.1P=github.com/example/board&.2P=B!${SHA}`);
  assert.deepEqual(r, {
    ok: true,
    host: "github.com",
    path: "example/board",
    board: "",
    revision: "B",
    commit: SHA,
  });
  assert.equal(target(r).redirect, `https://github.com/example/board/commit/${SHA}`);
  assert.equal(target(r).links.swh, `https://archive.softwareheritage.org/swh:1:rev:${SHA}`);
});

test("parameter order carries no meaning", () => {
  const a = parseQuery(`?.2P=rev-B!${SHA}&.1P=github.com/example/board`);
  const b = parseQuery(`?.1P=github.com/example/board&.2P=rev-B!${SHA}`);
  assert.deepEqual(a, b);
});

test("other parameters are ignored", () => {
  const r = parseQuery(`?x=1&.1P=github.com/example/board&.S=123&.2P=rev-B!${SHA}`);
  assert.equal(r.ok, true);
  assert.equal(r.commit, SHA);
});

test("a board after ! in .1P does not collide with a GitLab nested group", () => {
  const board = parseQuery(`?.1P=gitlab.com/a/b/c!controller&.2P=G1!${SHA}`);
  const nested = parseQuery(`?.1P=gitlab.com/a/b/c&.2P=G1!${SHA}`);
  assert.equal(board.path, "a/b/c");
  assert.equal(board.board, "controller");
  assert.equal(nested.path, "a/b/c");
  assert.equal(nested.board, "");
  assert.equal(target(board).redirect, `https://gitlab.com/a/b/c/-/commit/${SHA}`);
});

test("a date revision is a revision, not a commit", () => {
  const r = parseQuery("?.1P=github.com/o/r&.2P=20261128");
  assert.equal(r.revision, "20261128");
  assert.equal(r.commit, "");
  assert.equal(target(r).redirect, null);
  assert.equal(target(r).links.forge, "https://github.com/o/r");
});

test("a 7-character commit resolves; an archive needs the full 40", () => {
  const r = parseQuery("?.1P=github.com/o/r&.2P=rev-B!1a2b3c4");
  assert.equal(target(r).redirect, "https://github.com/o/r/commit/1a2b3c4");
  assert.equal(target(r).links.swh, null);
});

test("an unknown host is never redirected to", () => {
  const r = parseQuery(`?.1P=git.example.org/o/r&.2P=A!${SHA}`);
  assert.equal(r.ok, true);
  const t = target(r);
  assert.equal(t.redirect, null);
  assert.equal(t.links.repo, "https://git.example.org/o/r");
});

test("Codeberg uses /commit/", () => {
  const r = parseQuery(`?.1P=codeberg.org/o/r&.2P=A!${SHA}`);
  assert.equal(target(r).redirect, `https://codeberg.org/o/r/commit/${SHA}`);
});

test("malformed links are refused, not redirected", () => {
  const bad = [
    "",
    "?.2P=A",
    "?.1P=github.com",
    "?.1P=github.com/o",
    "?.1P=github.com/o/../r",
    "?.1P=github.com/o/r%2F..%2Fx",
    "?.1P=javascript:alert(1)/o/r",
    "?.1P=github.com/o/r&.2P=A!NOTHEX12",
    "?.1P=github.com/o/r&.2P=A!" + "a".repeat(41),
    "?.1P=github.com/o/r&.2P=rev B",
    "?.1P=github.com/o/r&.2P=rev+B",
    "?.1P=github.com/o/r&.2P=%ZZ",
    "?.1P=github.com/o/r!bad board",
    "?.1P=evil.com@github.com/o/r",
  ];
  for (const q of bad) {
    const r = parseQuery(q);
    assert.equal(r.ok, false, q);
  }
});

test("a percent-encoded / and ! decode to the same design", () => {
  const plain = parseQuery(`?.1P=github.com/example/board&.2P=rev-B!${SHA}`);
  const encoded = parseQuery(`?.1P=github.com%2Fexample%2Fboard&.2P=rev-B%21${SHA}`);
  assert.deepEqual(encoded, plain);
});

test("a typed text block resolves like the link", () => {
  const r = parseTextBlock("github.com/example/board rev B 1a2b3c4");
  assert.equal(r.ok, true);
  assert.equal(r.revision, "rev-B");
  assert.equal(r.commit, "1a2b3c4");
  assert.equal(target(r).redirect, "https://github.com/example/board/commit/1a2b3c4");
});

test("the spec's example text block resolves", () => {
  const r = parseTextBlock("github.com/example/board B 1a2b3c4");
  assert.equal(r.ok, true);
  assert.equal(r.revision, "B");
  assert.equal(r.commit, "1a2b3c4");
  assert.equal(target(r).redirect, "https://github.com/example/board/commit/1a2b3c4");
});

test("a text block with a preview or no commit has no commit", () => {
  const r = parseTextBlock("github.com/example/board rev B PR-18 preview");
  assert.equal(r.ok, true);
  assert.equal(r.commit, "");
  assert.equal(r.revision, "rev-B-PR-18-preview");
});

test("linkFor is the inverse of parseQuery", () => {
  for (const q of [
    `?.1P=github.com/example/board&.2P=rev-B!${SHA}`,
    `?.1P=gitlab.com/a/b/c!controller&.2P=G1!${SHA}`,
    "?.1P=github.com/o/r&.2P=A",
  ]) {
    const r = parseQuery(q);
    assert.equal(linkFor(r), `https://id.openhpid.org/${q}`);
    assert.deepEqual(parseQuery(new URL(linkFor(r)).search), r);
  }
});

test("a link without a commit is never redirected, even on a known forge", () => {
  // github.com/login/device is a two-segment path: only the commit requirement keeps it from redirecting.
  for (const q of ["?.1P=github.com/login/device", "?.1P=github.com/o/r&.2P=A", "?.1P=codeberg.org/user/logout"]) {
    const r = parseQuery(q);
    assert.equal(r.ok, true, q);
    assert.equal(target(r).redirect, null, q);
  }
});

test("only repository paths are accepted on a known forge", () => {
  const refused = [
    "?.1P=github.com/o/r/releases/download/v1/payload.exe&.2P=A!" + SHA,
    "?.1P=github.com/o/r/raw/main/x&.2P=A!" + SHA,
    "?.1P=codeberg.org/o/r/archive/main.zip&.2P=A!" + SHA,
    "?.1P=gitlab.com/o/r/-/raw/main/x.html&.2P=A!" + SHA,
    "?.1P=gitlab.com/o/-r&.2P=A!" + SHA,
  ];
  for (const q of refused) assert.equal(parseQuery(q).ok, false, q);
  assert.equal(parseQuery(`?.1P=gitlab.com/group/sub/repo&.2P=A!${SHA}`).ok, true);
});

test("a path segment outside letters, digits, '.', '_' and '-' is refused", () => {
  for (const seg of ["r~x", "r%x", "r;x", "r x", "r@x", "r:x"]) {
    const q = `?.1P=github.com/o/${encodeURIComponent(seg)}&.2P=A!${SHA}`;
    assert.equal(parseQuery(q).ok, false, q);
  }
});

test("a . or .. path segment is refused where the shape check allows depth", () => {
  for (const q of [`?.1P=gitlab.com/o/r/..&.2P=A!${SHA}`, `?.1P=gitlab.com/o/./r&.2P=A!${SHA}`, `?.1P=git.example.org/o/../r&.2P=A`]) {
    assert.equal(parseQuery(q).ok, false, q);
  }
});

test("no path segment on a known forge starts with -", () => {
  for (const q of [`?.1P=github.com/-/r&.2P=A!${SHA}`, `?.1P=codeberg.org/-/admin&.2P=A!${SHA}`]) {
    assert.equal(parseQuery(q).ok, false, q);
  }
});

test("a commit is 7 to 40 lowercase hex", () => {
  assert.equal(parseQuery(`?.1P=github.com/o/r&.2P=A!${SHA.toUpperCase()}`).ok, false);
  assert.equal(parseQuery("?.1P=github.com/o/r&.2P=A!abcdef1").ok, true);
  assert.equal(parseQuery("?.1P=github.com/o/r&.2P=A!abcdef").ok, false);
});

test("a host is matched case-insensitively", () => {
  const r = parseQuery(`?.1P=GitHub.COM/o/r&.2P=A!${SHA}`);
  assert.equal(r.host, "github.com");
  assert.equal(target(r).redirect, `https://github.com/o/r/commit/${SHA}`);
});

test("a dirty text block keeps its commit and is marked dirty", () => {
  const r = parseTextBlock("github.com/x/y rev B 5e6f708+dirty");
  assert.equal(r.commit, "5e6f708");
  assert.equal(r.revision, "rev-B");
  assert.equal(r.dirty, true);
});

test("a text block with only a date is a revision", () => {
  const r = parseTextBlock("github.com/x/y 20261213");
  assert.equal(r.revision, "20261213");
  assert.equal(r.commit, "");
});

test("a text block path may end in .git, and may stand alone", () => {
  assert.equal(parseTextBlock("github.com/example/board.git rev B 1a2b3c4").path, "example/board");
  const alone = parseTextBlock("github.com/x/y");
  assert.equal(alone.ok, true);
  assert.equal(alone.commit, "");
});

test("the spec's example link is 100 characters", () => {
  assert.equal(linkFor(parseFields("github.com/example/board", `B!${SHA}`)).length, 100);
});
