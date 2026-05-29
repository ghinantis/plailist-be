package models

type UserHistoryItem struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	Genre      string `json:"genre"`
	PlayCount  int    `json:"playCount"`
	LastPlayed string `json:"lastPlayed"`
}

type UserProfile struct {
	FavoriteGenres   []string          `json:"favoriteGenres"`
	FavoriteArtists  []string          `json:"favoriteArtists"`
	ListeningHistory []UserHistoryItem `json:"listeningHistory"`
}

type GenerateRequest struct {
	Prompt      string      `json:"prompt"`
	Mood        string      `json:"mood"`
	Genre       string      `json:"genre"`
	UserProfile UserProfile `json:"userProfile"`
}

type Track struct {
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	Genre    string `json:"genre"`
	Duration string `json:"duration"`
	Reason   string `json:"reason"`
}

type GenerateResponse struct {
	PlaylistName        string  `json:"playlistName"`
	PlaylistDescription string  `json:"playlistDescription"`
	Tracks              []Track `json:"tracks"`
}

type ExtendRequest struct {
	PlaylistLink   string      `json:"playlistLink"`
	ExistingTracks []Track     `json:"existingTracks"`
	UserProfile    UserProfile `json:"userProfile"`
	AdditionalVibe string      `json:"additionalVibe"`
	AccessToken    string      `json:"accessToken"`
}

type ExtendResponse struct {
	MatchingDescription string  `json:"matchingDescription"`
	NewTracks           []Track `json:"newTracks"`
}

type MusicProfileRequest struct {
	AccessToken string `json:"accessToken"`
}
