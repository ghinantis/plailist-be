package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"google.golang.org/genai"
	"service-plailist/internal/models"
)

// Generate handles POST /api/curate/generate
func (h *Handler) Generate(c *gin.Context) {
	var req models.GenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format request tidak valid", "details": err.Error()})
		return
	}

	if h.client == nil {
		log.Println("No Gemini SDK initialized, using backup generator.")
		c.JSON(http.StatusOK, mockCurate(req.Prompt, req.Mood, req.Genre))
		return
	}

	prompt := req.Prompt
	if prompt == "" {
		prompt = "Buat lagu yang enak didengar dan penuh kejutan"
	}

	moodStr := ""
	if req.Mood != "" {
		moodStr = "Mood utamanya adalah: " + req.Mood + "."
	}
	genreStr := ""
	if req.Genre != "" {
		genreStr = "Genre utamanya adalah: " + req.Genre + "."
	}
	favGenresStr := ""
	if len(req.UserProfile.FavoriteGenres) > 0 {
		favGenresStr = "Genre favorit user: " + strings.Join(req.UserProfile.FavoriteGenres, ", ") + "."
	}
	favArtistsStr := ""
	if len(req.UserProfile.FavoriteArtists) > 0 {
		favArtistsStr = "Artis favorit user: " + strings.Join(req.UserProfile.FavoriteArtists, ", ") + "."
	}
	historyStr := ""
	if len(req.UserProfile.ListeningHistory) > 0 {
		var parts []string
		for _, h := range req.UserProfile.ListeningHistory {
			parts = append(parts, fmt.Sprintf("\"%s\" oleh %s", h.Title, h.Artist))
		}
		historyStr = "Riwayat lagu yang sering diputar atau disukai user: " + strings.Join(parts, ", ") + "."
	}
	discoveryStr := ""
	if len(req.UserProfile.ListeningHistory) > 0 {
		discoveryStr = `- Rasio Rekomendasi (WAJIB): 85-90% lagu harus familier/serupa dengan selera & riwayat mendengar user di atas. Hanya 1-2 lagu dari total daftar yang boleh merupakan "discovery" (lagu yang mungkin belum pernah didengar user tapi sangat mungkin disukai). Untuk lagu discovery, awali field "reason" dengan "🔍 Rekomendasi Baru: ".`
	}

	instructionPrompt := fmt.Sprintf(`
      Anda adalah asisten kurator musik profesional untuk YouTube Music.
      Tugas anda adalah membuat sebuah playlist lagu (tracklist) yang sangat ideal sesuai keinginan pengguna.

      Informasi Pengguna:
      - Prompt spesifik pengguna: "%s"
      - %s
      - %s
      - %s
      - %s
      - %s

      Ketentuan kurasi lagu:
      1. Berikan antara 8 sampai 15 lagu nyata (riil), populer, dan orisinal yang dapat ditemukan dengan mudah di YouTube Music.
      2. Kombinasikan artis internasional terkenal dan rilis populer yang relevan.
      3. Setiap lagu harus dilengkapi dengan durasi perkiraan yang masuk akal (format "m:ss"), nama album yang benar, serta alasan (reason) tertulis singkat yang menarik (dalam Bahasa Indonesia) mengapa Anda memasukkan lagu ini berdasarkan prompt/sejarah mendengar mereka.
      4. %s

      Hasilkan output JSON yang tepat sesuai dengan struktur skema yang diminta.
    `, prompt, moodStr, genreStr, favGenresStr, favArtistsStr, historyStr, discoveryStr)

	log.Printf("Calling Gemini for prompt curation: \"%s\"", req.Prompt)

	resp, err := h.client.Models.GenerateContent(
		c.Request.Context(),
		"gemini-2.5-flash",
		genai.Text(instructionPrompt),
		&genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema: &genai.Schema{
				Type: "object",
				Properties: map[string]*genai.Schema{
					"playlistName":        {Type: "string", Description: "Nama yang kreatif, estetik, dan relevan untuk playlist ini."},
					"playlistDescription": {Type: "string", Description: "Deskripsi singkat playlist yang menjabarkan vibe lagunya dan hubungannya dengan selera user."},
					"tracks": {
						Type:        "array",
						Description: "Daftar lagu yang direkomendasikan.",
						Items: &genai.Schema{
							Type: "object",
							Properties: map[string]*genai.Schema{
								"title":    {Type: "string", Description: "Judul lagu asli."},
								"artist":   {Type: "string", Description: "Nama artis/penyanyi asli."},
								"album":    {Type: "string", Description: "Nama album lagu tersebut."},
								"genre":    {Type: "string", Description: "Genre utama lagu tersebut."},
								"duration": {Type: "string", Description: "Durasi lagu (misal '3:45')."},
								"reason":   {Type: "string", Description: "Alasan mengapa lagu ini dipilih untuk menemani playlist dalam Bahasa Indonesia."},
							},
							Required: []string{"title", "artist", "genre", "duration", "reason"},
						},
					},
				},
				Required: []string{"playlistName", "playlistDescription", "tracks"},
			},
		},
	)
	if err != nil {
		log.Printf("Error calling Gemini: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat playlist pintar", "details": err.Error()})
		return
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gemini returned empty candidate response"})
		return
	}

	var result models.GenerateResponse
	if err := json.Unmarshal([]byte(resp.Candidates[0].Content.Parts[0].Text), &result); err != nil {
		log.Printf("Error unmarshaling Gemini response: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal parsing output JSON dari AI", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
