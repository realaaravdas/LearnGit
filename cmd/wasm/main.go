//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/realaaravdas/LearnGit/internal/ui"
)

func main() {
	app := ui.NewApp()
	ui.Mount(app)

	// Remove initial boot splash if present
	doc := js.Global().Get("document")
	if splash := doc.Call("getElementById", "boot-splash"); !splash.IsNull() && !splash.IsUndefined() {
		splash.Call("remove")
	}

	select {}
}
