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
