// Command frozen-vectors checks that the conformance vectors keep every released vector's meaning
// (docs/design-v1.md, "Stability"). The released file's vectors must be the first vectors of the current file, in
// order. In each, every key must keep its value, except the ones that may follow a forge or be reworded: the
// redirect, the links, the canonical link, the error text and any warning. A key the current file adds to a released vector
// must hold a zero value (empty, false or null), so an old link gains no new meaning. A query with no .1P has no v1
// meaning, so its result may change; it keeps its place, kind and input. New vectors go after them.
//
//	go run ./cmd/frozen-vectors <released links.json> <current links.json>
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
)

// mayChange are the keys of a vector's "want" that are not part of its meaning.
var mayChange = map[string]bool{"redirect": true, "links": true, "link": true, "error": true, "warning": true}

type vector map[string]any

func load(name string) ([]vector, error) {
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var file struct {
		Vectors []vector `json:"vectors"`
	}
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return file.Vectors, nil
}

// noRepo reports whether v is a query with no .1P parameter, which has no v1 meaning (docs/design-v1.md,
// "Stability"). It reads parameter names as the parser does: the raw query split at "&", the name before "=".
func noRepo(v vector) bool {
	q, ok := v["input"].(string)
	if v["kind"] != "query" || !ok {
		return false
	}
	for part := range strings.SplitSeq(strings.TrimPrefix(q, "?"), "&") {
		if name, _, _ := strings.Cut(part, "="); name == ".1P" {
			return false
		}
	}
	return true
}

// meaning is a vector with "want" reduced to the keys that are its meaning.
func meaning(v vector) map[string]any {
	m := map[string]any{}
	for k, x := range v {
		if k != "want" {
			m[k] = x
		}
	}
	if noRepo(v) {
		return m
	}
	if w, ok := v["want"].(map[string]any); ok {
		for k, x := range w {
			if !mayChange[k] {
				m["want."+k] = x
			}
		}
	} else {
		m["want"] = v["want"]
	}
	return m
}

func zero(x any) bool {
	switch x := x.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case bool:
		return !x
	}
	return false
}

// compare returns one message per released vector whose meaning the current file changes or drops.
func compare(released, current []vector) []string {
	var bad []string
	for i, r := range released {
		if i >= len(current) {
			bad = append(bad, fmt.Sprintf("vector %d (%v %q) was removed", i, r["kind"], r["input"]))
			continue
		}
		rm, cm := meaning(r), meaning(current[i])
		var keys []string
		for k := range rm {
			keys = append(keys, k)
		}
		for k := range cm {
			if _, old := rm[k]; !old && !zero(cm[k]) {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !reflect.DeepEqual(rm[k], cm[k]) {
				bad = append(bad, fmt.Sprintf("vector %d (%v %q): %s was %v, now %v", i, r["kind"], r["input"], k, rm[k], cm[k]))
			}
		}
	}
	return bad
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: frozen-vectors <released links.json> <current links.json>")
		os.Exit(2)
	}
	released, err := load(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "frozen-vectors:", err)
		os.Exit(2)
	}
	current, err := load(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, "frozen-vectors:", err)
		os.Exit(2)
	}
	bad := compare(released, current)
	for _, b := range bad {
		fmt.Fprintln(os.Stderr, "frozen-vectors:", b)
	}
	if len(bad) > 0 {
		os.Exit(1)
	}
	fmt.Printf("frozen-vectors: all %d released vectors keep their meaning (%d now)\n", len(released), len(current))
}
