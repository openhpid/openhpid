// Package link parses, checks and builds OpenHPID links (docs/design-v1.md, decisions 10 and 13).
//
// A link carries a design in two IEC 61406-2 parameters:
//
//	.1P = <forge path>[!<board>]   e.g. github.com/example/board, or github.com/example/hw!boards/controller
//	.2P = <revision>[!<commit>]    e.g. B!1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d
//
// Each value is split at its last "!". The package has no I/O: the resolver page (compiled to WebAssembly),
// command-line tools and tests all use it, so the rules live in one place. testdata/conformance/links.json holds
// the cases any implementation must reproduce.
package link

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Base is the resolver's address; LinkFor builds links on it.
const Base = "https://id.openhpid.org/"

// Result is a parsed design, or the reason it could not be parsed.
type Result struct {
	OK       bool   `json:"ok"`
	Error    string `json:"error,omitempty"`
	Host     string `json:"host,omitempty"`
	Path     string `json:"path,omitempty"`
	Board    string `json:"board,omitempty"`
	Revision string `json:"revision,omitempty"`
	Commit   string `json:"commit,omitempty"`
	// Dirty marks a typed text block whose stamp ended in "+dirty": built with uncommitted changes.
	Dirty bool `json:"dirty,omitempty"`
}

// Links are the places a parsed design can be looked up. An empty string means none.
type Links struct {
	Forge     string `json:"forge"`
	Repo      string `json:"repo"`
	SWH       string `json:"swh"`
	SWHSearch string `json:"swh_search"`
}

// Target is where a parsed design leads. Redirect is set only for a commit in a repository on a known forge.
type Target struct {
	Redirect string `json:"redirect"`
	Links    Links  `json:"links"`
}

// forge describes a host whose repository, commit and folder URLs are known. shape checks that a path is a
// repository and not another route on the forge. tree is folder dir of the repository at commit c.
type forge struct {
	shape  func(segs []string) bool
	repo   func(p string) string
	commit func(p, c string) string
	tree   func(p, c, dir string) string
}

// noDash reports that no segment starts with "-" or "~": no repository name on the known forges does.
func noDash(segs []string) bool {
	for _, s := range segs {
		if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "~") {
			return false
		}
	}
	return true
}

func ownerRepo(segs []string) bool { return len(segs) == 2 && noDash(segs) }

// forges are the hosts redirected to. Only their commit pages, or a board's folder at the commit, are; any other
// host, and a link with no commit, gets a page. GitHub and Codeberg repositories are exactly owner/repo. GitLab
// nests groups, and no GitLab path segment starts with "-", which rules out its "/-/" routes. No segment on any of
// the three starts with "-".
var forges = map[string]forge{
	"github.com": {
		shape:  ownerRepo,
		repo:   func(p string) string { return "https://github.com/" + p },
		commit: func(p, c string) string { return "https://github.com/" + p + "/commit/" + c },
		tree:   func(p, c, dir string) string { return "https://github.com/" + p + "/tree/" + c + "/" + dir },
	},
	"gitlab.com": {
		shape:  func(segs []string) bool { return len(segs) >= 2 && noDash(segs) },
		repo:   func(p string) string { return "https://gitlab.com/" + p },
		commit: func(p, c string) string { return "https://gitlab.com/" + p + "/-/commit/" + c },
		tree:   func(p, c, dir string) string { return "https://gitlab.com/" + p + "/-/tree/" + c + "/" + dir },
	},
	"codeberg.org": {
		shape:  ownerRepo,
		repo:   func(p string) string { return "https://codeberg.org/" + p },
		commit: func(p, c string) string { return "https://codeberg.org/" + p + "/commit/" + c },
		tree:   func(p, c, dir string) string { return "https://codeberg.org/" + p + "/src/commit/" + c + "/" + dir },
	},
}

var (
	commitRE = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
	hostRE   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+(:[0-9]{1,5})?$`)
	// A name may start with "~" and a letter, digit or "_", for sourcehut-style owners (~user).
	segmentRE = regexp.MustCompile(`^(~[A-Za-z0-9_][A-Za-z0-9._-]*|[A-Za-z0-9._-]+)$`)
	// A typed revision word that is a commit followed by "+": a garbled "+dirty" (decision 16).
	garbledRE = regexp.MustCompile(`^[0-9a-f]{7,40}\+`)
	// A host label a WHATWG URL parser reads as a number, which makes the host an IPv4 address.
	numberRE = regexp.MustCompile(`^([0-9]+|0x[0-9a-f]*)$`)
	folderRE = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	fieldRE  = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	unsafeRE = regexp.MustCompile(`[^A-Za-z0-9._-]`)
)

func splitLast(v string) (string, string) {
	i := strings.LastIndex(v, "!")
	if i < 0 {
		return v, ""
	}
	return v[:i], v[i+1:]
}

func fail(msg string) Result { return Result{Error: msg} }

// reservedSuffixes are the name endings a known forge serves as something other than a repository, in any case:
// ".git" everywhere, GitLab's ".atom" feed, and Codeberg's ".atom" and ".rss" feeds and ".wiki", which it serves
// as aliases of the repository without the suffix.
var reservedSuffixes = map[string][]string{
	"github.com":   {".git"},
	"gitlab.com":   {".git", ".atom"},
	"codeberg.org": {".git", ".atom", ".rss", ".wiki"},
}

// reserved reports whether a known forge's path holds a name the forge reserves, so a link with it does not name
// one repository.
func reserved(host string, parts []string) bool {
	for _, p := range parts {
		p = strings.ToLower(p)
		for _, suffix := range reservedSuffixes[host] {
			if strings.HasSuffix(p, suffix) {
				return true
			}
		}
	}
	return false
}

// hostOK refuses a host a browser would not read as the same domain name: one whose last label is a number (a
// browser reads "0x7f.1" as 127.0.0.1, so the page would show one host and link another), and a port outside
// 1 to 65535, which makes no valid URL. hostRE has already checked the characters.
func hostOK(h string) bool {
	name, port, hasPort := strings.Cut(h, ":")
	if hasPort {
		// No leading zero: a browser opens ":080" as ":80", so the page would show one host and open another.
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 || port[0] == '0' {
			return false
		}
	}
	return !numberRE.MatchString(name[strings.LastIndex(name, ".")+1:])
}

// folderOK reports whether b is a folder in a repository, relative to its root: names from [A-Za-z0-9._-] joined
// by "/", with none empty, "." or "..", so it cannot leave the repository or name the root.
func folderOK(b string) bool {
	for _, s := range strings.Split(b, "/") {
		if !folderRE.MatchString(s) || s == "." || s == ".." {
			return false
		}
	}
	return true
}

// param returns the first value of a parameter, from the raw query so that "+" is not turned into a space: a
// stamp writes no "+", and one that arrives anyway is an error, not a space. found is false when the parameter
// is absent; ok is false when its escapes are malformed.
func param(query, name string) (value string, found, ok bool) {
	for part := range strings.SplitSeq(strings.TrimPrefix(query, "?"), "&") {
		key, val, _ := strings.Cut(part, "=")
		if key != name {
			continue
		}
		// Escapes must decode to valid UTF-8, as JavaScript's decodeURIComponent requires.
		v, err := url.PathUnescape(val)
		if err != nil || !utf8.ValidString(v) {
			return "", true, false
		}
		return v, true, true
	}
	return "", false, true
}

// ParseQuery parses a link's query string.
func ParseQuery(query string) Result {
	p1, found1, ok1 := param(query, ".1P")
	p2, _, ok2 := param(query, ".2P")
	if !found1 {
		return fail("The link has no .1P (repository) parameter.")
	}
	if !ok1 || !ok2 {
		return fail("The link has a malformed escape (%).")
	}
	return ParseFields(p1, p2)
}

// ParseFields parses the .1P and .2P values. Links and typed text blocks share it.
func ParseFields(p1, p2 string) Result {
	repo, board := splitLast(p1)
	parts := strings.Split(repo, "/")
	// A host name is ASCII. Checking that before lowercasing keeps a non-ASCII letter that lowercases to ASCII,
	// such as U+0130, from passing as a known forge.
	host := jsLower(parts[0])
	isASCII := !strings.ContainsFunc(parts[0], func(c rune) bool { return c >= utf8.RuneSelf })
	parts = parts[1:]
	if !isASCII || !hostRE.MatchString(host) || !hostOK(host) {
		shown := repo
		if len(parts) > 0 {
			shown = host
		}
		return fail(`"` + shown + `" is not a forge host name.`)
	}
	if len(parts) < 2 {
		return fail("The repository path must be host/owner/repo, with letters, digits, '.', '_' or '-', and '~' only at the start of a name and before a letter, digit or '_'.")
	}
	for _, s := range parts {
		if !segmentRE.MatchString(s) || s == "." || s == ".." {
			return fail("The repository path must be host/owner/repo, with letters, digits, '.', '_' or '-', and '~' only at the start of a name and before a letter, digit or '_'.")
		}
	}
	path := strings.Join(parts, "/")
	if f, known := forges[host]; known && (!f.shape(parts) || reserved(host, parts)) {
		return fail(`"` + host + "/" + path + `" is not a repository path on ` + host + ".")
	}
	if board != "" && !folderOK(board) {
		return fail("The board must be a folder in the repository: names of A-Z a-z 0-9 . _ - joined by /.")
	}
	revision, commit := splitLast(p2)
	if revision != "" && !fieldRE.MatchString(revision) {
		return fail("The revision has characters outside A-Z a-z 0-9 . _ -.")
	}
	if commit != "" && !commitRE.MatchString(commit) {
		return fail("The commit must be 7 to 40 lowercase hex characters.")
	}
	return Result{OK: true, Host: host, Path: path, Board: board, Revision: revision, Commit: commit}
}

// ParseTextBlock parses the text block printed on a board: "<forge path>[!<board>] <revision...> <commit>[+dirty]",
// e.g. "github.com/example/board B 1a2b3c4" or "github.com/example/hw!boards/controller B 1a2b3c4". The first word
// is the path, with the board after "!". The last word is the commit only when a revision comes before it, so
// "path 20261213" is a revision. Every other word is part of the revision, a word that names a folder included
// (decision 16). "+dirty" marks a build from uncommitted changes.
func ParseTextBlock(text string) Result {
	words := strings.FieldsFunc(text, isSpace)
	if len(words) == 0 {
		return fail("Type the line printed on the board.")
	}
	path := words[0]
	if rest, ok := strings.CutPrefix(path, "http://"); ok {
		path = rest
	} else {
		path = strings.TrimPrefix(path, "https://")
	}
	// Trim a trailing "/" and ".git" from the repository only: a board after "!" is a folder, refused if
	// malformed, not mapped to another.
	i := strings.LastIndex(path, "!")
	if i < 0 {
		i = len(path)
	}
	repo := strings.TrimRight(path[:i], "/")
	if strings.HasSuffix(strings.ToLower(repo), ".git") {
		repo = repo[:len(repo)-len(".git")]
	}
	path = repo + path[i:]
	last := jsLower(words[len(words)-1])
	dirty := strings.HasSuffix(last, "+dirty")
	sha := strings.TrimSuffix(last, "+dirty")
	if !dirty {
		sha = last
	}
	hasCommit := len(words) >= 3 && commitRE.MatchString(sha)
	revWords := words[1:]
	if hasCommit {
		revWords = words[1 : len(words)-1]
	}
	rev := unsafeRE.ReplaceAllString(strings.Join(revWords, "-"), "-")
	p2 := rev
	if hasCommit {
		p2 = rev + "!" + sha
	}
	r := ParseFields(path, p2)
	if !r.OK {
		return r
	}
	// The "-" mapping would lose a board printed after a space ("!b"), a commit written the link's way
	// ("B!1a2b3c4") or "+dirty" away from the commit ("+dirty", "1a2b3c4+dirty" as a revision). Refused, a later
	// reader can still give them a reading; accepted, they would stay lossy (decision 16). A "+" inside a
	// revision ("B+", "1.0.0+hw2") is the project's own and maps to "-" as any other character does; a commit
	// followed by "+" ("1a2b3c4+dirt") is a garbled "+dirty" and refused. strings.ToLower, not jsLower, is
	// deliberate: it lowers "İ" to "i", so "+DİRTY" is refused too, which is the safer reading.
	for _, w := range revWords {
		lw := strings.ToLower(w)
		if strings.Contains(w, "!") || strings.HasPrefix(w, "+") || strings.Contains(lw, "+dirty") || garbledRE.MatchString(lw) {
			return fail("A revision word has a '!' or a stray '+': print the board right after the repository path, and +dirty right after the commit.")
		}
	}
	if hasCommit && dirty {
		r.Dirty = true
	}
	return r
}

// jsLower lowercases as JavaScript's toLowerCase does for U+0130, Unicode's one unconditional special-case
// lowercase mapping, which Go's strings.ToLower does not apply: "İ" becomes "i" and U+0307, not ASCII "i".
// Without it a typed "İ" could pass as ASCII. Messages for Final_Sigma, a conditional mapping, may still differ.
func jsLower(s string) string { return strings.ToLower(strings.ReplaceAll(s, "\u0130", "i\u0307")) }

// isSpace is JavaScript's \s set (ECMA-262 WhiteSpace and LineTerminator), so a typed line splits the same
// way in every implementation: unlike Go's unicode.IsSpace it includes U+FEFF and excludes U+0085.
func isSpace(c rune) bool {
	switch c {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0x00A0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return c >= 0x2000 && c <= 0x200A
}

// Target returns where a parsed design leads: on a known forge, the commit, or with a board the board's folder at
// that commit. It must only be called on an OK result.
func (r Result) Target() Target {
	var swh string
	if len(r.Commit) == 40 {
		swh = "https://archive.softwareheritage.org/swh:1:rev:" + r.Commit
	}
	swhSearch := "https://archive.softwareheritage.org/browse/search/?q=" + url.QueryEscape(r.Host+"/"+r.Path)
	if f, known := forges[r.Host]; known {
		u := f.repo(r.Path)
		if r.Commit != "" && r.Board != "" {
			u = f.tree(r.Path, r.Commit, r.Board)
		} else if r.Commit != "" {
			u = f.commit(r.Path, r.Commit)
		}
		t := Target{Links: Links{Forge: u, Repo: f.repo(r.Path), SWH: swh, SWHSearch: swhSearch}}
		if r.Commit != "" {
			t.Redirect = u
		}
		return t
	}
	return Target{Links: Links{Repo: "https://" + r.Host + "/" + r.Path, SWH: swh, SWHSearch: swhSearch}}
}

// LinkFor builds the link for a parsed design: the inverse of ParseQuery. It is written as a literal string, so
// "/" and "!" stay unescaped.
func LinkFor(r Result) string {
	p1 := r.Host + "/" + r.Path
	if r.Board != "" {
		p1 += "!" + r.Board
	}
	p2 := r.Revision
	if r.Commit != "" {
		p2 += "!" + r.Commit
	}
	return Base + "?.1P=" + p1 + "&.2P=" + p2
}
