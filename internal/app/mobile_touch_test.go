package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestMobileTabTouchTarget checks that a click 20 DIPs above the middle of
// a tab's text still lands on the tab: its target reaches 44 DIPs.
func TestMobileTabTouchTarget(t *testing.T) {
	a := newTestApp()
	tracks := framesTracks(a)
	a.pl.Cue(tracks)
	a.pl.Hold(10 * time.Second)
	a.nowPlaying, a.npPane = true, paneLyrics
	tt := ui.NewTester(a.view, 390, 844)
	tt.Advance(2 * time.Second)
	tt.Frame()
	r, ok := tt.Find("Up Next")
	if !ok {
		t.Fatalf("no Up Next tab; texts: %v", tt.Texts())
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	tt.ClickAt(cx, cy-20)
	tt.Frame()
	if a.npPane != paneQueue {
		t.Fatalf("click 20 above the tab's text did not choose it: pane %d", a.npPane)
	}
}

// TestMobileNavTouchTarget checks that a click 20 DIPs above the middle of
// a drawer item's text still lands on the item: its target reaches 44 DIPs.
func TestMobileNavTouchTarget(t *testing.T) {
	a := newTestApp()
	a.navOpen = true
	tt := ui.NewTester(a.view, 390, 844)
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	r, ok := tt.Find("Liked Songs")
	if !ok {
		t.Fatalf("no Liked Songs item; texts: %v", tt.Texts())
	}
	before := a.route
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2-20)
	tt.Frame()
	if a.route == before {
		t.Fatalf("click 20 above the item chose nothing: route %+v", a.route)
	}
}
