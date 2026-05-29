# PLAI-LIST — Backend

REST API server untuk aplikasi kurasi musik PLAI-LIST. Menerima request dari frontend, memanggil Gemini AI untuk menghasilkan rekomendasi lagu, dan mengintegrasikan YouTube Data API v3 untuk membaca data playlist & riwayat lagu pengguna.

## Tech Stack

| Teknologi | Versi | Keterangan |
|---|---|---|
| Go | 1.25.6 | Bahasa utama |
| Gin | 1.12.0 | HTTP web framework |
| google.golang.org/genai | 1.58.0 | Gemini AI SDK |
| godotenv | 1.5.1 | Load variabel dari file `.env` |

## Fitur Utama

- **POST /api/curate/generate** — buat playlist baru dari prompt, mood, genre, dan profil pengguna
- **POST /api/curate/extend** — perpanjang playlist berdasarkan link YouTube Music; auto-fetch lagu dari playlist publik via YouTube API
- **POST /api/user/music-profile** — bangun profil selera musik dari riwayat video yang disukai pengguna di YouTube
- **Fallback Mock** — jika Gemini API key tidak tersedia, server tetap berjalan dan mengembalikan data dummy

## Struktur Folder

```
be/
├── main.go                        # Entry point: inisialisasi Gemini, setup router, CORS
└── internal/
    ├── models/
    │   └── models.go              # Semua struct data (Track, UserProfile, Request/Response, dll)
    ├── youtube/
    │   └── youtube.go             # YouTube API client: fetch playlist, build music profile
    └── handlers/
        ├── handler.go             # Struct Handler + konstruktor New()
        ├── generate.go            # Handler POST /api/curate/generate
        ├── extend.go              # Handler POST /api/curate/extend
        ├── profile.go             # Handler POST /api/user/music-profile
        └── mock.go                # Fallback mock untuk generate & extend
```

## Cara Menjalankan

### Prasyarat

- Go 1.21+
- API key Gemini (dari [Google AI Studio](https://aistudio.google.com))
- YouTube Data API v3 diaktifkan di Google Cloud Console (project yang sama dengan API key)

### 1. Konfigurasi environment

Buat file `.env` di folder `be/`:

```env
GEMINI_API_KEY="isi_api_key_gemini"
PORT=8080
```

### 2. Install dependensi

```bash
go mod tidy
```

### 3. Jalankan server

```bash
go run main.go
```

Server berjalan di `http://localhost:8080`.

### 4. Build binary

```bash
go build -o service-plailist .
./service-plailist
```

## API Endpoints

### `POST /api/curate/generate`

Membuat playlist baru dari prompt pengguna.

**Request body:**
```json
{
  "prompt": "lagu untuk belajar malam hari",
  "mood": "Focus",
  "genre": "Lo-Fi",
  "userProfile": {
    "favoriteGenres": ["Indie", "Lo-Fi"],
    "favoriteArtists": ["Hindia", "Feby Putri"],
    "listeningHistory": []
  }
}
```

**Response:** `GenerateResponse` — `playlistName`, `playlistDescription`, `tracks[]`

---

### `POST /api/curate/extend`

Menambahkan lagu ke playlist yang sudah ada. Jika `playlistLink` diisi, backend otomatis fetch lagu dari YouTube.

**Request body:**
```json
{
  "playlistLink": "https://music.youtube.com/playlist?list=PLxxxxxxx",
  "existingTracks": [],
  "additionalVibe": "lebih chill",
  "accessToken": "optional_oauth_token_for_private_playlist",
  "userProfile": { ... }
}
```

**Response:** `ExtendResponse` — `matchingDescription`, `newTracks[]`

---

### `POST /api/user/music-profile`

Membangun profil musik dari riwayat video yang disukai pengguna di YouTube (memerlukan OAuth token).

**Request body:**
```json
{
  "accessToken": "google_oauth_access_token"
}
```

**Response:** `UserProfile` — `favoriteGenres`, `favoriteArtists`, `listeningHistory[]`

## Environment Variables

| Variabel | Wajib | Keterangan |
|---|---|---|
| `GEMINI_API_KEY` | Ya | API key untuk Gemini AI |
| `GOOGLE_API_KEY` | Alternatif | Alias jika menggunakan nama lain |
| `PORT` | Tidak | Port server (default: `8080`) |
