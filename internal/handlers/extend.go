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
	"service-plailist/internal/youtube"
)

// Extend handles POST /api/curate/extend
func (h *Handler) Extend(c *gin.Context) {
	var req models.ExtendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format request tidak valid", "details": err.Error()})
		return
	}

	if len(req.ExistingTracks) == 0 && req.PlaylistLink == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Lagu existing atau link playlist YouTube Music tidak boleh kosong."})
		return
	}

	// Auto-fetch tracks from YouTube if a playlist link is given
	if req.PlaylistLink != "" {
		if playlistID := youtube.ExtractPlaylistID(req.PlaylistLink); playlistID != "" {
			fetched, err := youtube.FetchPlaylistTracks(playlistID, h.apiKey, req.AccessToken)
			if err != nil {
				log.Printf("Could not fetch playlist %s: %v", playlistID, err)
			} else if len(fetched) > 0 {
				req.ExistingTracks = fetched
				log.Printf("Auto-fetched %d tracks from playlist %s", len(fetched), playlistID)
			}
		}
	}

	if h.client == nil {
		log.Println("No Gemini SDK initialized, using backup extender.")
		c.JSON(http.StatusOK, mockExtend(req.PlaylistLink, req.ExistingTracks, req.AdditionalVibe))
		return
	}

	sourceContextStr := ""
	if req.PlaylistLink != "" {
		sourceContextStr = fmt.Sprintf("Pengguna memberikan link playlist YouTube Music eksisting: \"%s\".", req.PlaylistLink)
	}

	tracksListStr := "Pengguna tidak menyertakan contoh lagu dari playlist. Simpulkan vibe/genre dari nama atau konteks link playlist yang diberikan, lalu rekomendasikan lagu yang paling mungkin cocok dengan playlist tersebut."
	if len(req.ExistingTracks) > 0 {
		var lines []string
		for idx, t := range req.ExistingTracks {
			g := t.Genre
			if g == "" {
				g = "Tidak diketahui"
			}
			lines = append(lines, fmt.Sprintf("%d. \"%s\" oleh %s (Genre: %s)", idx+1, t.Title, t.Artist, g))
		}
		tracksListStr = "Berikut adalah contoh lagu yang ada dalam playlist tersebut:\n" + strings.Join(lines, "\n")
	}

	favGenres := ""
	if len(req.UserProfile.FavoriteGenres) > 0 {
		favGenres = "Genre favorit user: " + strings.Join(req.UserProfile.FavoriteGenres, ", ") + "."
	}
	adVibeStr := ""
	if req.AdditionalVibe != "" {
		adVibeStr = fmt.Sprintf("Vibe tambahan yang diinginkan pengguna: \"%s\"", req.AdditionalVibe)
	}

	extendPrompt := fmt.Sprintf(`
      Anda adalah asisten kurasi musik profesional YouTube Music dengan telinga yang sangat tajam terhadap genre.

      %s

      %s

      %s
      %s

      INSTRUKSI WAJIB — ikuti urutan ini dengan ketat:

      LANGKAH 1 — IDENTIFIKASI GENRE:
      Dari daftar lagu di atas, tentukan genre/sub-genre yang PALING DOMINAN secara spesifik.
      Contoh yang benar: "Indie Folk Indonesia", "K-Pop Ballad", "Retro Synthwave", "R&B Soul 90an", "Lo-Fi Hip Hop", "Acoustic Pop".
      JANGAN gunakan genre yang terlalu umum seperti "Pop" atau "Musik".

      LANGKAH 2 — REKOMENDASIKAN HANYA DALAM GENRE ITU:
      Pilih 5-8 lagu yang BENAR-BENAR berada dalam genre yang sama persis dengan hasil LANGKAH 1.
      - Jika playlist berisi lagu indie folk Indonesia → rekomendasikan HANYA indie folk Indonesia.
      - Jika playlist berisi K-Pop → rekomendasikan HANYA K-Pop.
      - Jika playlist berisi synthwave → rekomendasikan HANYA synthwave.
      - JANGAN campur genre yang berbeda, meskipun vibenya "mirip".
      - JANGAN pilih lagu yang sudah ada dalam daftar playlist.

      LANGKAH 3 — ISI matchingDescription:
      Tulis dalam Bahasa Indonesia: genre dominan yang teridentifikasi + mengapa lagu-lagu rekomendasi cocok secara genre dan atmosfer.

      Hasilkan output JSON yang tepat sesuai dengan struktur skema yang diminta.
    `, sourceContextStr, tracksListStr, favGenres, adVibeStr)

	log.Printf("Calling Gemini for extending playlist. Link: %s, tracks: %d", req.PlaylistLink, len(req.ExistingTracks))

	resp, err := h.client.Models.GenerateContent(
		c.Request.Context(),
		"gemini-2.5-flash",
		genai.Text(extendPrompt),
		&genai.GenerateContentConfig{
			ResponseMIMEType: "application/json",
			ResponseSchema: &genai.Schema{
				Type: "object",
				Properties: map[string]*genai.Schema{
					"matchingDescription": {
						Type:        "string",
						Description: "Penjelasan dalam bahasa Indonesia tentang kesamaan vibe, tempo, atau karakteristik dari playlist lagu eksisting tersebut.",
					},
					"newTracks": {
						Type:        "array",
						Description: "Daftar lagu-lagu pelengkap baru.",
						Items: &genai.Schema{
							Type: "object",
							Properties: map[string]*genai.Schema{
								"title":    {Type: "string", Description: "Judul lagu baru yang disarankan."},
								"artist":   {Type: "string", Description: "Artis penyanyi lagu baru."},
								"album":    {Type: "string", Description: "Album lagu baru."},
								"genre":    {Type: "string", Description: "Genre lagu baru."},
								"duration": {Type: "string", Description: "Durasi (misal '3:12')."},
								"reason":   {Type: "string", Description: "Alasan teknis/vibe mengapa lagu ini melengkapi daftar yang sudah ada."},
							},
							Required: []string{"title", "artist", "genre", "duration", "reason"},
						},
					},
				},
				Required: []string{"matchingDescription", "newTracks"},
			},
		},
	)
	if err != nil {
		log.Printf("Error calling Gemini: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyarankan lagu tambahan", "details": err.Error()})
		return
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gemini returned empty candidate response"})
		return
	}

	var result models.ExtendResponse
	if err := json.Unmarshal([]byte(resp.Candidates[0].Content.Parts[0].Text), &result); err != nil {
		log.Printf("Error unmarshaling Gemini response: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal parsing output JSON dari AI", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
