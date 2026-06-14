// Package audiodb is the library behind the audiodb command line:
// the HTTP client, request shaping, and the typed data models for TheAudioDB API.
//
// The Client here is the spine every command shares. It sets a real
// User-Agent, paces requests so a busy session stays polite, and retries the
// transient failures (429 and 5xx) that any public API throws under load.
package audiodb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Host is the site this client talks to.
const Host = "www.theaudiodb.com"

// Config holds all tuneable client settings.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns sensible defaults for the TheAudioDB free API.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://www.theaudiodb.com/api/v1/json/2",
		UserAgent: "audiodb-cli/0.1.0 (github.com/tamnd/audiodb-cli)",
		Rate:      300 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Artist is a music artist record from TheAudioDB.
type Artist struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Genre      string `json:"genre,omitempty"`
	Country    string `json:"country,omitempty"`
	FormedYear string `json:"formed_year,omitempty"`
	Members    string `json:"members,omitempty"`
	Biography  string `json:"biography,omitempty"`
}

// Album is a music album record from TheAudioDB.
type Album struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	ArtistID   string `json:"artist_id,omitempty"`
	ArtistName string `json:"artist,omitempty"`
	Year       string `json:"year,omitempty"`
	Genre      string `json:"genre,omitempty"`
	Label      string `json:"label,omitempty"`
	Score      string `json:"score,omitempty"`
}

// Track is a music track record from TheAudioDB.
type Track struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	AlbumID     string `json:"album_id,omitempty"`
	AlbumName   string `json:"album,omitempty"`
	Duration    string `json:"duration_ms,omitempty"`
	Genre       string `json:"genre,omitempty"`
	TrackNumber string `json:"track_number,omitempty"`
	MusicVideo  string `json:"music_video,omitempty"`
}

// Client talks to TheAudioDB API over HTTP.
type Client struct {
	HTTP      *http.Client
	cfg       Config
	mu        sync.Mutex
	lastReq   time.Time
}

// NewClient returns a Client with DefaultConfig settings.
func NewClient() *Client {
	return NewClientWithConfig(DefaultConfig())
}

// NewClientWithConfig returns a Client configured with the given Config.
func NewClientWithConfig(cfg Config) *Client {
	return &Client{
		HTTP: &http.Client{Timeout: cfg.Timeout},
		cfg:  cfg,
	}
}

// SearchArtist searches for artists by name.
func (c *Client) SearchArtist(ctx context.Context, name string) ([]*Artist, error) {
	reqURL := c.cfg.BaseURL + "/search.php?s=" + url.QueryEscape(name)
	body, err := c.Get(ctx, reqURL)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Artists []struct {
			IDArtist        string `json:"idArtist"`
			StrArtist       string `json:"strArtist"`
			StrGenre        string `json:"strGenre"`
			StrCountry      string `json:"strCountry"`
			IntFormedYear   string `json:"intFormedYear"`
			IntMembers      string `json:"intMembers"`
			StrBiographyEN  string `json:"strBiographyEN"`
		} `json:"artists"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode artists: %w", err)
	}
	if resp.Artists == nil {
		return nil, nil
	}
	out := make([]*Artist, len(resp.Artists))
	for i, a := range resp.Artists {
		out[i] = &Artist{
			ID:         a.IDArtist,
			Name:       a.StrArtist,
			Genre:      a.StrGenre,
			Country:    a.StrCountry,
			FormedYear: a.IntFormedYear,
			Members:    a.IntMembers,
			Biography:  a.StrBiographyEN,
		}
	}
	return out, nil
}

// Discography returns all albums for a given artist name.
func (c *Client) Discography(ctx context.Context, artistName string) ([]*Album, error) {
	reqURL := c.cfg.BaseURL + "/discography.php?s=" + url.QueryEscape(artistName)
	body, err := c.Get(ctx, reqURL)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Album []struct {
			IDAlbum         string `json:"idAlbum"`
			StrAlbum        string `json:"strAlbum"`
			IDartist        string `json:"idArtist"`
			StrArtist       string `json:"strArtist"`
			IntYearReleased string `json:"intYearReleased"`
			StrGenre        string `json:"strGenre"`
			StrLabel        string `json:"strLabel"`
			IntScore        string `json:"intScore"`
		} `json:"album"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode discography: %w", err)
	}
	if resp.Album == nil {
		return nil, nil
	}
	out := make([]*Album, len(resp.Album))
	for i, a := range resp.Album {
		out[i] = &Album{
			ID:         a.IDAlbum,
			Name:       a.StrAlbum,
			ArtistID:   a.IDartist,
			ArtistName: a.StrArtist,
			Year:       a.IntYearReleased,
			Genre:      a.StrGenre,
			Label:      a.StrLabel,
			Score:      a.IntScore,
		}
	}
	return out, nil
}

// SearchAlbum searches for albums by artist name and album name.
func (c *Client) SearchAlbum(ctx context.Context, artistName, albumName string) ([]*Album, error) {
	reqURL := c.cfg.BaseURL + "/searchalbum.php?s=" + url.QueryEscape(artistName) + "&a=" + url.QueryEscape(albumName)
	body, err := c.Get(ctx, reqURL)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Album []struct {
			IDAlbum         string `json:"idAlbum"`
			StrAlbum        string `json:"strAlbum"`
			IDartist        string `json:"idArtist"`
			StrArtist       string `json:"strArtist"`
			IntYearReleased string `json:"intYearReleased"`
			StrGenre        string `json:"strGenre"`
			StrLabel        string `json:"strLabel"`
			IntScore        string `json:"intScore"`
		} `json:"album"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode album: %w", err)
	}
	if resp.Album == nil {
		return nil, nil
	}
	out := make([]*Album, len(resp.Album))
	for i, a := range resp.Album {
		out[i] = &Album{
			ID:         a.IDAlbum,
			Name:       a.StrAlbum,
			ArtistID:   a.IDartist,
			ArtistName: a.StrArtist,
			Year:       a.IntYearReleased,
			Genre:      a.StrGenre,
			Label:      a.StrLabel,
			Score:      a.IntScore,
		}
	}
	return out, nil
}

// SearchTrack searches for tracks by artist name and track name.
func (c *Client) SearchTrack(ctx context.Context, artistName, trackName string) ([]*Track, error) {
	reqURL := c.cfg.BaseURL + "/searchtrack.php?s=" + url.QueryEscape(artistName) + "&t=" + url.QueryEscape(trackName)
	body, err := c.Get(ctx, reqURL)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Track []struct {
			IDTrack       string `json:"idTrack"`
			StrTrack      string `json:"strTrack"`
			IDAlbum       string `json:"idAlbum"`
			StrAlbum      string `json:"strAlbum"`
			IntDuration   string `json:"intDuration"`
			StrGenre      string `json:"strGenre"`
			IntTrackNumber string `json:"intTrackNumber"`
			StrMusicVid   string `json:"strMusicVid"`
		} `json:"track"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("decode track: %w", err)
	}
	if resp.Track == nil {
		return nil, nil
	}
	out := make([]*Track, len(resp.Track))
	for i, t := range resp.Track {
		out[i] = &Track{
			ID:          t.IDTrack,
			Name:        t.StrTrack,
			AlbumID:     t.IDAlbum,
			AlbumName:   t.StrAlbum,
			Duration:    t.IntDuration,
			Genre:       t.StrGenre,
			TrackNumber: t.IntTrackNumber,
			MusicVideo:  t.StrMusicVid,
		}
	}
	return out, nil
}

// Get fetches url and returns the response body. It paces and retries according
// to the client's settings.
func (c *Client) Get(ctx context.Context, reqURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, reqURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", reqURL, lastErr)
}

func (c *Client) do(ctx context.Context, reqURL string) (body []byte, retry bool, err error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

// pace blocks until at least Rate has passed since the previous request.
func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.lastReq); wait > 0 {
		time.Sleep(wait)
	}
	c.lastReq = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
