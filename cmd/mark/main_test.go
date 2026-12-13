package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRun checks that mark draws a valid link and refuses anything the resolver would not accept.
func TestRun(t *testing.T) {
	good := "https://id.openhpid.org/?.1P=github.com/example/board&.2P=B!1a2b3c4"
	out := filepath.Join(t.TempDir(), "m.svg")
	if err := run([]string{good}, "M", out); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(out); err != nil || !strings.HasPrefix(string(b), "<svg") {
		t.Fatalf("output %q, %v", b, err)
	}
	for _, c := range []struct {
		args        []string
		level, want string
	}{
		{nil, "Q", "give one link"},
		{[]string{good, good}, "Q", "give one link"},
		{[]string{"https://example.org/?.1P=github.com/o/r"}, "Q", "must start with"},
		{[]string{"https://id.openhpid.org/?.1P=evil.com@github.com/o/r"}, "Q", "not a valid link"},
		{[]string{good}, "L", "level must be Q or M"},
	} {
		err := run(c.args, c.level, filepath.Join(t.TempDir(), "x.svg"))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("run(%q, %q) = %v, want an error containing %q", c.args, c.level, err, c.want)
		}
	}
}

// TestWebMark checks that the mark on openhpid.org (web/mark.svg) is what this command draws for the example link,
// so the page cannot drift from the mark's definition. Regenerate it with the command in the failure message.
func TestWebMark(t *testing.T) {
	const example = "https://id.openhpid.org/?.1P=github.com/example/board&.2P=B!1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d"
	out := filepath.Join(t.TempDir(), "mark.svg")
	if err := run([]string{example}, "Q", out); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../web/mark.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("web/mark.svg is out of date: go run ./cmd/mark -o web/mark.svg '%s'", example)
	}
}
