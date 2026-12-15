package main

import "testing"

func vec(kind, input string, ok bool, revision string) vector {
	v := vector{Kind: kind, Input: input}
	v.Want.OK = ok
	v.Want.Revision = revision
	return v
}

func TestCompare(t *testing.T) {
	released := []vector{vec("query", "a", true, "B"), vec("text", "b", false, "")}
	cases := []struct {
		name    string
		current []vector
		bad     int
	}{
		{"unchanged", released, 0},
		{"appended", append(append([]vector{}, released...), vec("query", "c", true, "C")), 0},
		{"removed", released[:1], 1},
		{"reordered", []vector{released[1], released[0]}, 2},
		{"field changed", []vector{vec("query", "a", true, "C"), released[1]}, 1},
		{"refused became accepted", []vector{released[0], vec("text", "b", true, "")}, 1},
		{"input changed", []vector{vec("query", "a2", true, "B"), released[1]}, 1},
		{"inserted before", []vector{vec("query", "z", true, "Z"), released[0], released[1]}, 2},
	}
	for _, c := range cases {
		if got := compare(released, c.current); len(got) != c.bad {
			t.Errorf("%s: %d problems %q, want %d", c.name, len(got), got, c.bad)
		}
	}
}

// TestRepoVectorsLoad checks that the checker reads the repo's own file, so a field renamed in links.json does not
// pass silently as an empty one.
func TestRepoVectorsLoad(t *testing.T) {
	vs, err := load("../../testdata/conformance/links.json")
	if err != nil {
		t.Fatal(err)
	}
	accepted := 0
	for _, v := range vs {
		if v.Want.OK {
			accepted++
			if v.Want.Host == "" {
				t.Errorf("%s %q: accepted with no host", v.Kind, v.Input)
			}
		}
	}
	if accepted == 0 {
		t.Fatal("no accepted vectors")
	}
}
