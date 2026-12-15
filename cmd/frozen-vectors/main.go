// Command frozen-vectors checks that the conformance vectors keep every released vector's meaning
// (docs/design-v1.md, "Stability"): the released file's vectors are the first vectors of the current file, in
// order, each with the same kind, input, result (accepted or refused) and, when accepted, the same parsed fields.
// Redirect and link URLs and error wording may change. New vectors go after them.
//
//	go run ./cmd/frozen-vectors <released links.json> <current links.json>
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type vector struct {
	Kind   string `json:"kind"`
	Input  string `json:"input"`
	Input2 string `json:"input2"`
	Want   struct {
		OK       bool   `json:"ok"`
		Host     string `json:"host"`
		Path     string `json:"path"`
		Board    string `json:"board"`
		Revision string `json:"revision"`
		Commit   string `json:"commit"`
		Dirty    bool   `json:"dirty"`
	} `json:"want"`
}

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

// compare returns one message per released vector whose meaning the current file changes or drops.
func compare(released, current []vector) []string {
	var bad []string
	for i, r := range released {
		if i >= len(current) {
			bad = append(bad, fmt.Sprintf("vector %d (%s %q) was removed", i, r.Kind, r.Input))
			continue
		}
		if c := current[i]; c != r {
			bad = append(bad, fmt.Sprintf("vector %d (%s %q) changed meaning: was %+v, now %+v", i, r.Kind, r.Input, r, c))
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
