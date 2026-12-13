// Search for docs.openhpid.org, using the index Pagefind builds at deploy (/pagefind/). Results are written as text
// with textContent: an excerpt's markup is dropped, not rendered.
const $ = (id) => document.getElementById(id);

let pagefind;
try {
  pagefind = await import("/pagefind/pagefind.js");
  await pagefind.init();
} catch (e) {
  $("status").textContent = `Search could not start (${e.message}).`;
}

let latest = 0;
async function run() {
  const query = $("q").value.trim();
  const ul = $("results");
  if (!pagefind || !query) {
    ul.replaceChildren();
    if (pagefind) $("status").textContent = "Type to search.";
    return;
  }
  const mine = ++latest;
  const found = await pagefind.search(query);
  const data = await Promise.all(found.results.slice(0, 20).map((r) => r.data()));
  if (mine !== latest) return; // a newer query has started
  ul.replaceChildren(
    ...data.map((d) => {
      const li = document.createElement("li");
      const a = document.createElement("a");
      a.href = d.url;
      const title = document.createElement("span");
      title.textContent = d.meta?.title || d.url;
      const excerpt = document.createElement("small");
      excerpt.textContent = new DOMParser().parseFromString(d.excerpt, "text/html").body.textContent;
      a.append(title, excerpt);
      li.append(a);
      return li;
    }),
  );
  $("status").textContent = found.results.length ? `${found.results.length} found.` : "Nothing found.";
}

$("search").addEventListener("submit", (e) => e.preventDefault());
$("q").addEventListener("input", run);
