package audiodb_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/audiodb-cli/audiodb"
)

func newTestClient(baseURL string) *audiodb.Client {
	cfg := audiodb.DefaultConfig()
	cfg.BaseURL = baseURL
	cfg.Rate = 0
	return audiodb.NewClientWithConfig(cfg)
}

func TestSearchArtist(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search.php" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("s") != "coldplay" {
			t.Errorf("unexpected s param: %s", r.URL.Query().Get("s"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"artists":[{"idArtist":"111239","strArtist":"Coldplay","strGenre":"Alternative Rock","strCountry":"England","intFormedYear":"1996","intMembers":"4","strBiographyEN":"A rock band."}]}`))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	artists, err := c.SearchArtist(context.Background(), "coldplay")
	if err != nil {
		t.Fatal(err)
	}
	if len(artists) != 1 {
		t.Fatalf("want 1 artist, got %d", len(artists))
	}
	a := artists[0]
	if a.ID != "111239" {
		t.Errorf("ID = %q, want 111239", a.ID)
	}
	if a.Name != "Coldplay" {
		t.Errorf("Name = %q, want Coldplay", a.Name)
	}
	if a.Genre != "Alternative Rock" {
		t.Errorf("Genre = %q, want Alternative Rock", a.Genre)
	}
	if a.Country != "England" {
		t.Errorf("Country = %q, want England", a.Country)
	}
}

func TestDiscography(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/discography.php" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"album":[{"idAlbum":"2110183","strAlbum":"X&Y","idArtist":"111239","strArtist":"Coldplay","intYearReleased":"2005","strGenre":"Alternative Rock","strLabel":"Parlophone","intScore":"8.4"},{"idAlbum":"2110184","strAlbum":"Parachutes","idArtist":"111239","strArtist":"Coldplay","intYearReleased":"2000","strGenre":"Alternative Rock","strLabel":"Parlophone","intScore":"9.0"}]}`))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	albums, err := c.Discography(context.Background(), "coldplay")
	if err != nil {
		t.Fatal(err)
	}
	if len(albums) != 2 {
		t.Fatalf("want 2 albums, got %d", len(albums))
	}
	if albums[0].Name != "X&Y" {
		t.Errorf("albums[0].Name = %q, want X&Y", albums[0].Name)
	}
	if albums[0].Year != "2005" {
		t.Errorf("albums[0].Year = %q, want 2005", albums[0].Year)
	}
}

func TestSearchAlbum(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/searchalbum.php" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("s") != "coldplay" || q.Get("a") != "x&y" {
			t.Errorf("unexpected params s=%q a=%q", q.Get("s"), q.Get("a"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"album":[{"idAlbum":"2110183","strAlbum":"X&Y","idArtist":"111239","strArtist":"Coldplay","intYearReleased":"2005","strGenre":"Alternative Rock","strLabel":"Parlophone","intScore":"8.4"}]}`))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	albums, err := c.SearchAlbum(context.Background(), "coldplay", "x&y")
	if err != nil {
		t.Fatal(err)
	}
	if len(albums) != 1 {
		t.Fatalf("want 1 album, got %d", len(albums))
	}
	if albums[0].Label != "Parlophone" {
		t.Errorf("Label = %q, want Parlophone", albums[0].Label)
	}
	if albums[0].Score != "8.4" {
		t.Errorf("Score = %q, want 8.4", albums[0].Score)
	}
}

func TestSearchTrack(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/searchtrack.php" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"track":[{"idTrack":"32425523","strTrack":"The Scientist","idAlbum":"2110180","strAlbum":"A Rush of Blood to the Head","intDuration":"309000","strGenre":"Alternative Rock","intTrackNumber":"2","strMusicVid":"https://www.youtube.com/watch?v=RB-RcX5DS5A"}]}`))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	tracks, err := c.SearchTrack(context.Background(), "coldplay", "the scientist")
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 {
		t.Fatalf("want 1 track, got %d", len(tracks))
	}
	tr := tracks[0]
	if tr.Name != "The Scientist" {
		t.Errorf("Name = %q, want The Scientist", tr.Name)
	}
	if tr.AlbumName != "A Rush of Blood to the Head" {
		t.Errorf("AlbumName = %q, want A Rush of Blood to the Head", tr.AlbumName)
	}
	if tr.Duration != "309000" {
		t.Errorf("Duration = %q, want 309000", tr.Duration)
	}
	if tr.TrackNumber != "2" {
		t.Errorf("TrackNumber = %q, want 2", tr.TrackNumber)
	}
}

func TestSearchArtistNullResult(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"artists":null}`))
	}))
	defer srv.Close()

	c := newTestClient(srv.URL)
	artists, err := c.SearchArtist(context.Background(), "unknownxyzartist")
	if err != nil {
		t.Fatal(err)
	}
	if artists != nil {
		t.Errorf("expected nil for no results, got %v", artists)
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"artists":[{"idArtist":"1","strArtist":"Test"}]}`))
	}))
	defer srv.Close()

	cfg := audiodb.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := audiodb.NewClientWithConfig(cfg)

	artists, err := c.SearchArtist(context.Background(), "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(artists) != 1 {
		t.Fatalf("want 1 artist after retry, got %d", len(artists))
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}
