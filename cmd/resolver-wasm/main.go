//go:build js && wasm

// Command resolver-wasm exposes the link package to the resolver page (resolver/). The page renders; every rule
// is decided here, by the same package the command-line tools and tests use.
//
// It sets a global object "openhpid" with two functions, each returning a view of the lookup:
//
//	openhpid.parseQuery(search)   a link's query string, e.g. location.search
//	openhpid.parseTextBlock(text) the text block printed on a board
//
// A view has ok and error, the parsed fields, and for an ok result redirect, links and link.
package main

import (
	"syscall/js"

	"github.com/openhpid/openhpid/link"
)

func view(r link.Result) any {
	v := map[string]any{
		"ok":       r.OK,
		"error":    r.Error,
		"host":     r.Host,
		"path":     r.Path,
		"board":    r.Board,
		"revision": r.Revision,
		"commit":   r.Commit,
		"dirty":    r.Dirty,
	}
	if !r.OK {
		return v
	}
	t := r.Target()
	v["redirect"] = t.Redirect
	v["links"] = map[string]any{
		"forge":     t.Links.Forge,
		"repo":      t.Links.Repo,
		"swh":       t.Links.SWH,
		"swhSearch": t.Links.SWHSearch,
	}
	v["link"] = link.LinkFor(r)
	return v
}

func wrap(f func(string) link.Result) js.Func {
	return js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 {
			return view(f(""))
		}
		return view(f(args[0].String()))
	})
}

func main() {
	js.Global().Set("openhpid", map[string]any{
		"parseQuery":     wrap(link.ParseQuery),
		"parseTextBlock": wrap(link.ParseTextBlock),
		"base":           link.Base,
	})
	// Keep the exported functions alive for the page's lifetime.
	select {}
}
