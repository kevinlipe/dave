//go:build linux || openbsd

package render

/*
#cgo pkg-config: x11
#include <X11/Xlib.h>

static int dave_intern_motif(void) {
	Display *d = XOpenDisplay(NULL);
	if (d == NULL)
		return -1;
	XInternAtom(d, "_MOTIF_WM_HINTS", False);
	XCloseDisplay(d);
	return 0;
}
*/
import "C"

import "github.com/veandco/go-sdl2/sdl"

// makeMotifAtom sees that the X server knows the atom _MOTIF_WM_HINTS
// before SDL makes the window. SDL looks the atom up without creating it,
// and if no program has created it yet, as under a bare dwm, SDL marks the
// window transient for the root window instead, and dwm floats every
// transient window: a small one in the middle of the screen, never tiled.
// An atom lasts until the server resets, so a short connection of our own
// is enough. Under Wayland there is nothing to do.
func makeMotifAtom() {
	if d, _ := sdl.GetCurrentVideoDriver(); d != "x11" {
		return
	}
	C.dave_intern_motif()
}
