package main

import "testing"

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
	a, b := vec("query", "a", true, "B"), vec("text", "b", false, "")
	released := []vector{a, b}
	cases := []struct {
		name    string
		current []vector
		bad     bool
	}{
		{"unchanged", released, false},
		{"appended", []vector{a, b, vec("query", "c", true, "C")}, false},
		{"redirect, error and links reworded", []vector{with(a, "redirect", "https://x"), with(with(b, "error", "no"), "links", "y")}, false},
		{"new key with a zero value", []vector{with(a, "serial", ""), b}, false},
		{"removed", []vector{a}, true},
		{"reordered", []vector{b, a}, true},
		{"inserted before", []vector{vec("query", "z", true, "Z"), a, b}, true},
		{"field changed", []vector{with(a, "revision", "C"), b}, true},
		{"field renamed", []vector{with(with(a, "revision", nil), "rev", "B"), b}, true},
		{"field dropped", []vector{with(a, "revision", nil), b}, true},
		{"new key with a value", []vector{with(a, "serial", "x"), b}, true},
		{"refused became accepted", []vector{a, with(b, "ok", true)}, true},
		{"input changed", []vector{vec("query", "a2", true, "B"), b}, true},
		{"input2 added", []vector{func() vector { c := with(a, "ok", true); c["input2"] = "x"; return c }(), b}, true},
	}
	for _, c := range cases {
		got := compare(released, c.current)
		if (len(got) > 0) != c.bad {
			t.Errorf("%s: problems %q, want problems: %v", c.name, got, c.bad)
		}
	}
}

// TestRepoVectorsLoad checks that the repo's own file loads and that every vector has the keys the meaning
// rests on, so a key renamed or dropped there before a release is seen here.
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
		if w["ok"] == true {
			for _, k := range accepted {
				if _, has := w[k]; !has {
					t.Errorf("vector %d (%v %q): accepted with no %q", i, v["kind"], v["input"], k)
				}
			}
		}
	}
}
