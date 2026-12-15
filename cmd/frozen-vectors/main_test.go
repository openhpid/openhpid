package main

import (
	"strings"
	"testing"

	"github.com/openhpid/openhpid/link"
)

func vec(kind, input string, ok bool, revision string) vector {
	want := map[string]any{"ok": ok, "redirect": "https://example.com/" + input, "error": ""}
	if ok {
		want["revision"] = revision
	} else {
		want["error"] = "refused"
	}
	return vector{"kind": kind, "input": input, "want": want}
}

// with returns a copy of v with want[key] set to x, or removed when x is nil.
func with(v vector, key string, x any) vector {
	w := map[string]any{}
	for k, y := range v["want"].(map[string]any) {
		w[k] = y
	}
	if x == nil {
		delete(w, key)
	} else {
		w[key] = x
	}
	c := vector{}
	for k, y := range v {
		c[k] = y
	}
	c["want"] = w
	return c
}

func TestCompare(t *testing.T) {
	a, b := vec("query", "?.1P=github.com/o/a", true, "B"), vec("text", "b", false, "")
	released := []vector{a, b}
	cases := []struct {
		name    string
		current []vector
		bad     bool
	}{
		{"unchanged", released, false},
		{"appended", []vector{a, b, vec("query", "?.1P=github.com/o/c", true, "C")}, false},
		{"redirect, error and links reworded", []vector{with(a, "redirect", "https://x"), with(with(b, "error", "no"), "links", "y")}, false},
		{"new key with a zero value", []vector{with(a, "serial", ""), b}, false},
		{"warning added", []vector{with(a, "warning", "the commit looks mistyped"), b}, false},
		{"removed", []vector{a}, true},
		{"reordered", []vector{b, a}, true},
		{"inserted before", []vector{vec("query", "?.1P=github.com/o/z", true, "Z"), a, b}, true},
		{"field changed", []vector{with(a, "revision", "C"), b}, true},
		{"field renamed", []vector{with(with(a, "revision", nil), "rev", "B"), b}, true},
		{"field dropped", []vector{with(a, "revision", nil), b}, true},
		{"new key with a value", []vector{with(a, "serial", "x"), b}, true},
		{"refused text became accepted", []vector{a, with(with(b, "ok", true), "revision", "R")}, false},
		{"input changed", []vector{vec("query", "?.1P=github.com/o/a2", true, "B"), b}, true},
		{"input2 added", []vector{func() vector { c := with(a, "ok", true); c["input2"] = "x"; return c }(), b}, true},
	}
	for _, c := range cases {
		got := compare(released, c.current)
		if (len(got) > 0) != c.bad {
			t.Errorf("%s: problems %q, want problems: %v", c.name, got, c.bad)
		}
	}
}

// TestAcceptedTextStaysFixed checks that only a refused typed text is free: an accepted one keeps its fields and
// stays accepted.
func TestAcceptedTextStaysFixed(t *testing.T) {
	x := vec("text", "github.com/o/r B 1a2b3c4", true, "B")
	if got := compare([]vector{x}, []vector{with(x, "revision", "C")}); len(got) == 0 {
		t.Error("accepted text changed a field: no problem reported")
	}
	if got := compare([]vector{x}, []vector{with(with(x, "ok", false), "revision", nil)}); len(got) == 0 {
		t.Error("accepted text became refused: no problem reported")
	}
}

// TestRefusedLinkStaysRefused checks that a refused link with a .1P cannot become accepted, unlike a typed text.
func TestRefusedLinkStaysRefused(t *testing.T) {
	q := vec("query", "?.1P=example.org/o/r~x", false, "")
	if got := compare([]vector{q}, []vector{with(with(q, "ok", true), "host", "example.org")}); len(got) == 0 {
		t.Error("refused link became accepted: no problem reported")
	}
}

// TestCompareNoRepo checks that a query with no .1P, which has no v1 meaning, may change its result but keeps its
// place, kind and input.
func TestCompareNoRepo(t *testing.T) {
	n := vec("query", "?.2P=A", false, "")
	released := []vector{n}
	if got := compare(released, []vector{with(with(n, "ok", true), "host", "h")}); len(got) > 0 {
		t.Errorf("gaining a meaning: %q", got)
	}
	if got := compare(released, []vector{vec("query", "?.2P=B", false, "")}); len(got) == 0 {
		t.Error("input changed: no problem reported")
	}
	if got := compare(released, nil); len(got) == 0 {
		t.Error("removed: no problem reported")
	}
	for _, q := range []string{"", "?", "?.2P=A", "?x=.1P"} {
		if !noRepo(vec("query", q, false, "")) {
			t.Errorf("%q: read as having a .1P", q)
		}
	}
	for _, q := range []string{"?.1P=a", "?.2P=A&.1P=", "?x=1&.1P"} {
		if noRepo(vec("query", q, false, "")) {
			t.Errorf("%q: read as having no .1P", q)
		}
	}
}

// TestNoRepoMatchesParser checks that noRepo reads a query as the parser does, over every query vector: a query
// has no .1P exactly when the parser says so.
func TestNoRepoMatchesParser(t *testing.T) {
	vs, err := load("../../testdata/conformance/links.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"", "?", "&.1P", ".1P", "?.1p=github.com/o/r", "?%2E1P=github.com/o/r", "??.1P=x", "?.1P=%zz"} {
		vs = append(vs, vector{"kind": "query", "input": q})
	}
	for _, v := range vs {
		if v["kind"] != "query" {
			continue
		}
		q := v["input"].(string)
		parserNoRepo := link.ParseQuery(q).Error == "The link has no .1P (repository) parameter."
		if noRepo(v) != parserNoRepo {
			t.Errorf("%q: noRepo %v, parser %v", q, noRepo(v), parserNoRepo)
		}
	}
}

// TestRepoVectorsLoad checks that the repo's own file loads and that every vector has the keys the meaning
// rests on, so a key renamed or dropped there before a release is seen here. It also refuses two keys that differ
// only in case: Go's encoding/json matches keys case-insensitively and JavaScript does not, so the Go tests and
// this checker would read different values.
func TestRepoVectorsLoad(t *testing.T) {
	vs, err := load("../../testdata/conformance/links.json")
	if err != nil {
		t.Fatal(err)
	}
	accepted := []string{"host", "path", "board", "revision", "commit", "dirty"}
	for i, v := range vs {
		w, ok := v["want"].(map[string]any)
		if !ok || v["kind"] == nil || v["input"] == nil || w["ok"] == nil {
			t.Fatalf("vector %d lacks kind, input or want.ok", i)
		}
		for _, m := range []map[string]any{v, w} {
			var keys []string
			for k := range m {
				for _, o := range keys {
					// EqualFold is the folding encoding/json uses, wider than ToLower (U+017F matches "s").
					if strings.EqualFold(k, o) {
						t.Errorf("vector %d: keys %q and %q differ only in case", i, o, k)
					}
				}
				keys = append(keys, k)
			}
		}
		if w["ok"] == true {
			for _, k := range accepted {
				if _, has := w[k]; !has {
					t.Errorf("vector %d (%v %q): accepted with no %q", i, v["kind"], v["input"], k)
				}
			}
		}
	}
}
