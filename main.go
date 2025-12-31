package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

type URLStore struct {
	urls map[string]string
}

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortURL string `json:"short_url"`
	Original string `json:"original"`
}

var store = &URLStore{
	urls: make(map[string]string),
}

func generateShortCode() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	code := make([]byte, 6)
	for i := range code {
		code[i] = chars[rand.Intn(len(chars))]
	}
	return string(code)
}

func (s *URLStore) Add(url string) string {
	code := generateShortCode()
	s.urls[code] = url
	return code
}

func (s *URLStore) Get(code string) (string, bool) {
	url, exists := s.urls[code]
	return url, exists
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html>
	<head><title>URL Shortener</title></head>
	<body style="font-family: Arial; max-width: 600px; margin: 50px auto;">
		<h1>🔗 Simple URL Shortener</h1>
		<p>POST to <code>/shorten</code> with JSON: <code>{"url": "https://example.com"}</code></p>
		<p>GET <code>/:code</code> to redirect</p>
		<p>GET <code>/stats</code> to see all URLs</p>
		<hr>
		<p>Total URLs: %d</p>
	</body>
	</html>
	`
	fmt.Fprintf(w, html, len(store.urls))
}

func shortenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	code := store.Add(req.URL)
	resp := ShortenResponse{
		ShortURL: fmt.Sprintf("http://localhost:8080/%s", code),
		Original: req.URL,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/")
	
	if code == "" || code == "favicon.ico" {
		return
	}

	url, exists := store.Get(code)
	if !exists {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url, http.StatusFound)
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(store.urls)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			homeHandler(w, r)
		} else if r.URL.Path == "/shorten" {
			shortenHandler(w, r)
		} else if r.URL.Path == "/stats" {
			statsHandler(w, r)
		} else {
			redirectHandler(w, r)
		}
	})

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
