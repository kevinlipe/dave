//go:build !(linux || openbsd)

package render

// makeMotifAtom is for X11; see motif.go.
func makeMotifAtom() {}
