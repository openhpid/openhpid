// Command mark writes the OpenHPID QR mark for a link as SVG (docs/design-v1.md, "The QR mark"): the QR code in the
// IEC 61406-2 bevelled frame, with its quiet zone and light border, in module units. Scale it to the module size
// when placing it.
//
// Usage:
//
//	go run ./cmd/mark [-level Q|M] [-o mark.svg] 'https://id.openhpid.org/?.1P=...&.2P=...'
//
// The link must be one the resolver accepts; mark refuses anything else rather than draw a mark that leads nowhere.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"rsc.io/qr/coding"

	"github.com/openhpid/openhpid/link"
	"github.com/openhpid/openhpid/mark"
)

func main() {
	level := flag.String("level", "Q", "error correction: Q, or M where Q does not fit")
	out := flag.String("o", "", "output file (default standard output)")
	flag.Parse()
	if err := run(flag.Args(), *level, *out); err != nil {
		fmt.Fprintln(os.Stderr, "mark:", err)
		os.Exit(1)
	}
}

func run(args []string, level, out string) error {
	if len(args) != 1 {
		return fmt.Errorf("give one link, e.g. %s?.1P=github.com/example/board&.2P=B!<commit>", link.Base)
	}
	url := args[0]
	query, ok := strings.CutPrefix(url, link.Base)
	if !ok {
		return fmt.Errorf("the link must start with %s", link.Base)
	}
	if r := link.ParseQuery(query); !r.OK {
		return fmt.Errorf("not a valid link: %s", r.Error)
	}
	l := map[string]coding.Level{"Q": coding.Q, "M": coding.M}[level]
	if level != "Q" && level != "M" {
		return fmt.Errorf("level must be Q or M, not %q", level)
	}
	code, err := mark.Encode(url, l)
	if err != nil {
		return err
	}
	title := fmt.Sprintf("OpenHPID mark: QR code version %d at error correction %s for %s", (code.Size-17)/4, level, url)
	svg := mark.SVG(code, title) + "\n"
	if out == "" {
		_, err = os.Stdout.WriteString(svg)
		return err
	}
	return os.WriteFile(out, []byte(svg), 0o644)
}
