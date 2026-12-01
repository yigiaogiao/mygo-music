package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mygo-music/internal/music"
)

// A phone shows no dots on a song: the menu behind them is a desktop's, too
// large for a finger, and it covered the list it was opened over.
func TestSongMenuHiddenOnPhone(t *testing.T) {
	a := newTestApp()
	a.playlists["42"] = &music.Playlist{ID: "42", Name: "飙升榜", Tracks: []music.Track{song("1", "宝船", "DOUDOU")}}
	a.route = route{page: pagePlaylist, src: "fake", id: "42"}
	tt := ui.NewTester(a.view, 390, 844)
	tt.Frame()

	if err := tt.Click("More"); err == nil {
		t.Error("a phone showed the dots of a song's menu")
	}
}

// A right click on a song's row opens its menu without playing it: it plays
// the song and puts it next, and the copying, downloading and page-opening it
// used to offer are gone.
func TestSongMenuOnRightClick(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("9", "当前", "某人")})
	a.playlists["42"] = &music.Playlist{ID: "42", Name: "飙升榜", Tracks: []music.Track{
		song("1", "一张相片", "林宥嘉"), song("2", "宝船", "DOUDOU"),
	}}
	a.route = route{page: pagePlaylist, src: "fake", id: "42"}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()

	if err := tt.RightClick("一张相片"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Copy Link"); err == nil {
		t.Error("still offered to copy a link")
	}
	tt.CloseMenu()

	if err := tt.RightClick("宝船"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Play Next"); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	if q := a.pl.Queue(); len(q) != 2 || q[0].ID != "9" || q[1].ID != "2" {
		t.Errorf("the queue is %v, not the song playing then the one put next", q)
	}
	if a.pl.Current().ID != "9" {
		t.Error("putting the song next played it")
	}

	if err := tt.RightClick("一张相片"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Play"); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	tt.Frame()
	if id := a.pl.Current().ID; id != "1" {
		t.Errorf("playing went to %s", id)
	}
}
