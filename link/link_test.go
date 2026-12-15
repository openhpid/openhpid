package link

import (
	"encoding/json"
	"net/url"
	"os"
	"path"
	"strings"
	"testing"
)

// vector is one case of testdata/conformance/links.json.
type vector struct {
	Kind   string `json:"kind"`
	Input  string `json:"input"`
	Input2 string `json:"input2"`
	Want   struct {
		OK       bool   `json:"ok"`
		Error    string `json:"error"`
		Host     string `json:"host"`
		Path     string `json:"path"`
		Board    string `json:"board"`
		Revision string `json:"revision"`
		Commit   string `json:"commit"`
		Dirty    bool   `json:"dirty"`
		Redirect string `json:"redirect"`
		Links    Links  `json:"links"`
		Link     string `json:"link"`
	} `json:"want"`
}

func loadVectors(t *testing.T) []vector {
	t.Helper()
	data, err := os.ReadFile("../testdata/conformance/links.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Vectors []vector `json:"vectors"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	if len(file.Vectors) == 0 {
		t.Fatal("no vectors")
	}
	return file.Vectors
}

// TestConformance checks every case in the shared vectors: the parsed fields or the error, the redirect, the links
// and the canonical link.
func TestConformance(t *testing.T) {
	for _, v := range loadVectors(t) {
		t.Run(v.Kind+" "+v.Input, func(t *testing.T) {
			var r Result
			switch v.Kind {
			case "query":
				r = ParseQuery(v.Input)
			case "text":
				r = ParseTextBlock(v.Input)
			case "fields":
				r = ParseFields(v.Input, v.Input2)
			default:
				t.Fatalf("unknown kind %q", v.Kind)
			}
			w := v.Want
			if r.OK != w.OK || r.Error != w.Error {
				t.Fatalf("ok=%v error=%q, want ok=%v error=%q", r.OK, r.Error, w.OK, w.Error)
			}
			if !r.OK {
				return
			}
			got := [6]string{r.Host, r.Path, r.Board, r.Revision, r.Commit, boolString(r.Dirty)}
			want := [6]string{w.Host, w.Path, w.Board, w.Revision, w.Commit, boolString(w.Dirty)}
			if got != want {
				t.Fatalf("fields %q, want %q", got, want)
			}
			tg := r.Target()
			if tg.Redirect != w.Redirect {
				t.Errorf("redirect %q, want %q", tg.Redirect, w.Redirect)
			}
			if tg.Links != w.Links {
				t.Errorf("links %+v, want %+v", tg.Links, w.Links)
			}
			if l := LinkFor(r); l != w.Link {
				t.Errorf("link %q, want %q", l, w.Link)
			}
		})
	}
}

func boolString(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// TestRedirectsStayOnKnownForges checks the property the resolver's safety rests on, over every vector: a redirect
// only ever goes to a commit page on a known forge, or with a board to that board's folder at the commit, never to
// another host or route.
func TestRedirectsStayOnKnownForges(t *testing.T) {
	prefixes := map[string]string{
		"github.com":   "https://github.com/",
		"gitlab.com":   "https://gitlab.com/",
		"codeberg.org": "https://codeberg.org/",
	}
	for _, v := range loadVectors(t) {
		if v.Kind != "query" {
			continue
		}
		r := ParseQuery(v.Input)
		if !r.OK {
			continue
		}
		red := r.Target().Redirect
		if red == "" {
			continue
		}
		p, known := prefixes[r.Host]
		want := ""
		if known && r.Board != "" {
			want = forges[r.Host].tree(r.Path, r.Commit, r.Board)
		} else if known {
			want = forges[r.Host].commit(r.Path, r.Commit)
		}
		if !known || r.Commit == "" || red != want || red[:len(p)] != p {
			t.Errorf("%q redirects to %q", v.Input, red)
		}
		// Independent of the board check: the redirect stays under the repository and has no "." or ".."
		// segment or empty segment that a browser or forge would resolve elsewhere.
		u, err := url.Parse(red)
		if err != nil || u.RawQuery != "" || u.Fragment != "" || path.Clean(u.Path) != u.Path ||
			!strings.HasPrefix(red, forges[r.Host].repo(r.Path)+"/") {
			t.Errorf("%q redirects outside its repository: %q", v.Input, red)
		}
	}
}

// TestRoundTrip checks that LinkFor is the inverse of ParseQuery for every valid query vector.
func TestRoundTrip(t *testing.T) {
	for _, v := range loadVectors(t) {
		if v.Kind != "query" {
			continue
		}
		r := ParseQuery(v.Input)
		if !r.OK {
			continue
		}
		l := LinkFor(r)
		back := ParseQuery(l[len(Base):])
		if back != r {
			t.Errorf("%q: link %q parses back to %+v, want %+v", v.Input, l, back, r)
		}
	}
}

// TestRevisionCharacters checks that each character outside the revision set becomes one "-", a character outside
// the Basic Multilingual Plane included. The former JavaScript gave two, one for each UTF-16 code unit.
func TestRevisionCharacters(t *testing.T) {
	r := ParseTextBlock("github.com/o/r B \U0001F600 1a2b3c4d")
	if !r.OK || r.Revision != "B--" {
		t.Fatalf("got %+v, want revision B--", r)
	}
}

// TestHostIsASCII checks that a host with a non-ASCII letter is refused even when it lowercases to ASCII. The
// former JavaScript accepted U+212A (Kelvin sign) as "k", reading a host that is not the one written.
func TestHostIsASCII(t *testing.T) {
	for _, q := range []string{"?.1P=%E2%84%AAexample.com/o/r&.2P=B!1a2b3c4d", "?.1P=g%C4%B0thub.com/o/r&.2P=B!1a2b3c4d"} {
		if r := ParseQuery(q); r.OK {
			t.Errorf("%s: accepted as %+v", q, r)
		}
	}
}
