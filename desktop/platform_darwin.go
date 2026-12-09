//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

// gotty_screen_size returns the usable area of the main screen, excluding the
// menu bar and the Dock, in points.
static void gotty_screen_size(int* w, int* h) {
	NSRect frame = [[NSScreen mainScreen] visibleFrame];
	*w = (int)frame.size.width;
	*h = (int)frame.size.height;
}

// gotty_activate brings the window to the front and centers it. Without this
// an app launched from a terminal or a detached process can end up behind the
// active window with no visible indication that it started.
static void gotty_activate(void* handle) {
	NSWindow* win = (NSWindow*)handle;
	[win center];
	[NSApp activateIgnoringOtherApps:YES];
	[win makeKeyAndOrderFront:nil];
}
*/
import "C"

import "unsafe"

func screenSize() (int, int) {
	var w, h C.int
	C.gotty_screen_size(&w, &h)
	return int(w), int(h)
}

func activateWindow(handle unsafe.Pointer) {
	C.gotty_activate(handle)
}
