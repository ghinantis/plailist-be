package youtube

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"service-plailist/internal/models"
)

type snippet struct {
	Title                  string `json:"title"`
	ChannelTitle           string `json:"channelTitle"`
	VideoOwnerChannelTitle string `json:"videoOwnerChannelTitle"`
}

type playlistItem struct {
	Snippet snippet `json:"snippet"`
}

type videoItem struct {
	Snippet snippet `json:"snippet"`
}

type videosResponse struct {
	Items []videoItem `json:"items"`
}

var titleSuffixes = []string{
	" (Official Video)", " (Official Music Video)", " (Official Audio)",
	" (Lyrics Video)", " (Lyric Video)", " (Audio)", " (HD)", " (4K)",
	" (Live)", " (Music Video)", " (Visualizer)", " (Acoustic)",
	" [Official Video]", " [Official Music Video]", " [Official Audio]",
	" [Lyrics Video]", " [Lyric Video]", " [HD]", " [4K]", " [Live]",
	" [Music Video]",
}

// ExtractPlaylistID pulls the "list" query param from a YouTube URL.
func ExtractPlaylistID(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return u.Query().Get("list")
}

func stripSuffixes(title string) string {
	for _, s := range titleSuffixes {
		title = strings.ReplaceAll(title, s, "")
	}
	return strings.TrimSpace(title)
}

func parseArtistTitle(title, fallbackArtist string) (artist, songTitle string) {
	if parts := strings.SplitN(title, " - ", 2); len(parts) == 2 && len(parts[0]) < 60 {
		return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	}
	if parts := strings.SplitN(title, " – ", 2); len(parts) == 2 && len(parts[0]) < 60 {
		return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	}
	return fallbackArtist, title
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 10 * time.Second}
}

// FetchPlaylistTracks calls the YouTube Data API v3 to get tracks from a playlist.
// Uses apiKey for public playlists; accessToken (Bearer) for private ones.
func FetchPlaylistTracks(playlistID, apiKey, accessToken string) ([]models.Track, error) {
	endpoint := fmt.Sprintf(
		"https://www.googleapis.com/youtube/v3/playlistItems?part=snippet&maxResults=30&playlistId=%s",
		url.QueryEscape(playlistID),
	)
	if accessToken == "" {
		endpoint += "&key=" + url.QueryEscape(apiKey)
	}

	req, _ := http.NewRequest("GET", endpoint, nil)
	if accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}

	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("YouTube API status %d", resp.StatusCode)
	}

	var body struct {
		Items []playlistItem `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}

	var tracks []models.Track
	for _, item := range body.Items {
		title := item.Snippet.Title
		artist := item.Snippet.VideoOwnerChannelTitle

		if title == "Deleted video" || title == "Private video" {
			continue
		}

		artist, title = parseArtistTitle(title, artist)
		title = stripSuffixes(title)
		tracks = append(tracks, models.Track{Title: title, Artist: artist})
	}
	return tracks, nil
}

// BuildProfileFromYouTube fetches liked videos via OAuth and returns a UserProfile.
func BuildProfileFromYouTube(accessToken string) (models.UserProfile, error) {
	req, _ := http.NewRequest("GET",
		"https://www.googleapis.com/youtube/v3/videos?part=snippet&myRating=like&maxResults=50",
		nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := httpClient().Do(req)
	if err != nil {
		return models.UserProfile{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return models.UserProfile{}, fmt.Errorf("YouTube API status %d", resp.StatusCode)
	}

	var ytResp videosResponse
	if err := json.NewDecoder(resp.Body).Decode(&ytResp); err != nil {
		return models.UserProfile{}, err
	}

	artistCount := make(map[string]int)
	var history []models.UserHistoryItem

	for idx, item := range ytResp.Items {
		title := item.Snippet.Title
		artist := item.Snippet.ChannelTitle

		artist, title = parseArtistTitle(title, artist)
		title = stripSuffixes(title)

		artistCount[artist]++
		history = append(history, models.UserHistoryItem{
			ID:         fmt.Sprintf("yt-%d", idx),
			Title:      title,
			Artist:     artist,
			PlayCount:  1,
			LastPlayed: "Disukai di YouTube",
		})

		if len(history) >= 20 {
			break
		}
	}

	type entry struct {
		name  string
		count int
	}
	var sorted []entry
	for name, count := range artistCount {
		sorted = append(sorted, entry{name, count})
	}
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j].count > sorted[j-1].count; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	var topArtists []string
	for _, e := range sorted {
		topArtists = append(topArtists, e.name)
		if len(topArtists) >= 8 {
			break
		}
	}

	return models.UserProfile{
		FavoriteGenres:   []string{},
		FavoriteArtists:  topArtists,
		ListeningHistory: history,
	}, nil
}
