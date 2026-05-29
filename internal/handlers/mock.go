package handlers

import (
	"fmt"
	"math/rand"
	"time"

	"service-plailist/internal/models"
)

func mockCurate(prompt, mood, genre string) models.GenerateResponse {
	songs := []models.Track{
		{Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours", Genre: "Synthpop", Duration: "3:20", Reason: "Cocok dengan vibe energetik retro synthpop modern."},
		{Title: "As It Was", Artist: "Harry Styles", Album: "Harry's House", Genre: "Indie Pop", Duration: "2:47", Reason: "Melodi pop yang santai namun berenergi tinggi untuk mood positif Anda."},
		{Title: "Bohemian Rhapsody", Artist: "Queen", Album: "A Night at the Opera", Genre: "Rock", Duration: "5:54", Reason: "Klasik rock legendaris yang ideal untuk pengalaman mendengarkan yang mendalam."},
		{Title: "Perfect", Artist: "Ed Sheeran", Album: "Divide", Genre: "Pop", Duration: "4:23", Reason: "Balada pop romantis yang manis, sempurna untuk rilaksasi sore hari."},
		{Title: "Sweater Weather", Artist: "The Neighbourhood", Album: "I Love You.", Genre: "Alternative", Duration: "4:00", Reason: "Suasana alternatif melankolis yang hangat untuk mood cozy Anda."},
		{Title: "Starboy", Artist: "The Weeknd ft. Daft Punk", Album: "Starboy", Genre: "R&B/Pop", Duration: "3:50", Reason: "Sentuhan beat elektronik Daft Punk yang adiktif mendukung perjalanan malam."},
		{Title: "Don't Start Now", Artist: "Dua Lipa", Album: "Future Nostalgia", Genre: "Dance pop", Duration: "3:03", Reason: "Nuansa disco-funk modern yang otomatis membangkitkan gairah berdansa."},
		{Title: "Somebody That I Used to Know", Artist: "Gotye", Album: "Making Mirrors", Genre: "Indie Pop", Duration: "4:04", Reason: "Lagu nostalgia indie pop dengan lirik emosional."},
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	count := 5 + r.Intn(3)
	if count > len(songs) {
		count = len(songs)
	}

	shuffled := make([]models.Track, len(songs))
	copy(shuffled, songs)
	r.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	playlistName := "Curated Vibe: " + mood
	if mood == "" {
		playlistName = "Curated Vibe: " + genre
	}
	if mood == "" && genre == "" {
		playlistName = "Curated Vibe: Custom Choice"
	}

	playlistDescription := fmt.Sprintf("A curated list inspired by your preference \"%s\" blending smoothly with your profile.", prompt)
	if prompt == "" {
		playlistDescription = "A curated list inspired by your preference \"Mood & Genre selection\" blending smoothly with your profile."
	}

	return models.GenerateResponse{
		PlaylistName:        playlistName,
		PlaylistDescription: playlistDescription,
		Tracks:              shuffled[:count],
	}
}

func mockExtend(playlistLink string, existingTracks []models.Track, additionalVibe string) models.ExtendResponse {
	suggestions := []models.Track{
		{Title: "Flowers", Artist: "Miley Cyrus", Album: "Endless Summer Vacation", Genre: "Pop", Duration: "3:20", Reason: "Menyempurnakan alur playlist dengan melodi empowerment pop modern."},
		{Title: "Cruel Summer", Artist: "Taylor Swift", Album: "Lover", Genre: "Pop", Duration: "2:58", Reason: "Harmoni synth-pop catchy yang mengikat transisi lagu di sekitarnya."},
		{Title: "Stay", Artist: "The Kid LAROI & Justin Bieber", Album: "F*CK LOVE 3: OVER YOU", Genre: "Pop/Synthpop", Duration: "2:21", Reason: "Menambah tempo cepat (up-tempo) yang dinamis pada playlist Anda."},
		{Title: "Levitating", Artist: "Dua Lipa", Album: "Future Nostalgia", Genre: "Disco Pop", Duration: "3:23", Reason: "Funk-bass retro yang meningkatkan dinamika lagu-lagu sebelumnya."},
		{Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", Genre: "Indie Rock/Pop", Duration: "3:35", Reason: "Beat gitar akustik santai yang menjaga transisi atmosfer tetap seimbang."},
	}

	sourceDesc := "mendeteksi dinamika harmoni pop/kontemporer modern dari trek Anda"
	if playlistLink != "" {
		sourceDesc = fmt.Sprintf("mendeteksi pola dari link playlist \"%s\"", playlistLink)
	}

	desc := fmt.Sprintf("Analisis AI %s. Tambahan trek berikut melengkapi energi ini dengan tempo & vibe yang serupa", sourceDesc)
	if additionalVibe != "" {
		desc += fmt.Sprintf(" (\"%s\")", additionalVibe)
	}
	desc += "."

	return models.ExtendResponse{
		MatchingDescription: desc,
		NewTracks:           suggestions,
	}
}
