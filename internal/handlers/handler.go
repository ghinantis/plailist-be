package handlers

import "google.golang.org/genai"

// Handler holds shared dependencies for all HTTP handlers.
type Handler struct {
	client *genai.Client
	apiKey string
}

// New creates a Handler with the given Gemini client and API key.
func New(client *genai.Client, apiKey string) *Handler {
	return &Handler{client: client, apiKey: apiKey}
}
