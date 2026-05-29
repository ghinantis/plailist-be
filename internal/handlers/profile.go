package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"service-plailist/internal/models"
	"service-plailist/internal/youtube"
)

// MusicProfile handles POST /api/user/music-profile
func (h *Handler) MusicProfile(c *gin.Context) {
	var req models.MusicProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.AccessToken == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "accessToken diperlukan"})
		return
	}

	profile, err := youtube.BuildProfileFromYouTube(req.AccessToken)
	if err != nil {
		log.Printf("YouTube API request failed: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "Gagal mengambil data YouTube", "details": err.Error()})
		return
	}

	log.Printf("Music profile built: %d songs, %d artists from YouTube liked videos",
		len(profile.ListeningHistory), len(profile.FavoriteArtists))
	c.JSON(http.StatusOK, profile)
}
