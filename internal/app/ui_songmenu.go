package app

import (
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
)

// songMenu is three dots that open the menu of tr.
func (a *app) songMenu(c *ui.Context, tr *music.Track, size float32, color ui.Color) ui.Element {
	b := iconButton(c, iconMore, size, color, T("More"))
	// A phone has no second button to open a menu of its own, and the menu
	// the system shows over the page is made for a pointer, its rows too
	// small for a finger and covering what's under it: the dots stay off.
	if a.mobile(c) {
		return b.Hidden(true)
	}
	b.Menu(a.songItems(tr, "", nil, -1))
	return b
}

// songItems builds the menu of what can be done with tr, behind its dots or
// a right click on its row: playing it, playing it next, and adding it to a
// playlist or taking it out of pid, the playlist it is listed in, if set. list
// is the songs it is listed among, and i is where it is in them, for playing
// it or putting it next; without one, as on the song playing, only the
// playlist's items show.
func (a *app) songItems(tr *music.Track, pid string, list []music.Track, i int) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		if i >= 0 && i < len(list) {
			if m.Item(T("Play")).Chosen() {
				a.pl.PlayTrack(list, i)
			}
			if m.Item(T("Play Next")).Chosen() {
				a.pl.PlayNext(list, i)
			}
		}
		a.playlistItems(m, tr, pid)
	}
}
