//go:build windows

package ui

import (
	"bytes"
	_ "embed"

	"github.com/maussoft/note4win/internal/doc"
)

// With --demo note4win opens with a text that is not saved yet, to make a
// screenshot of it. The settings are the defaults and are not saved.

//go:embed demo.txt
var demoText []byte

// demoSelection is selected in the text of the demo.
var demoSelection = []byte("many gigabytes")

// openDemo puts the text of the demo in the window, in text or binary mode.
func (a *App) openDemo(binary bool) {
	text := bytes.ReplaceAll(demoText, []byte("\r\n"), []byte("\n"))
	text = bytes.ReplaceAll(text, []byte("\n"), []byte("\r\n"))
	a.ed.Insert(text, doc.Other)
	at := int64(bytes.Index(text, demoSelection))
	a.ed.Select(0, 0) // scroll back to the top
	a.ed.Select(at, at+int64(len(demoSelection)))
	if binary {
		a.setBinary(true)
	}
}
