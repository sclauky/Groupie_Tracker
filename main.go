package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

type Artist struct {
	Id           int      `json:"id"`
	Name         string   `json:"name"`
	Image        string   `json:"image"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

func fetchArtists() ([]Artist, error) {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var artists []Artist
	if err := json.NewDecoder(resp.Body).Decode(&artists); err != nil {
		return nil, err
	}
	return artists, nil
}

func filterArtists(artists []Artist, query string) []Artist {
	if query == "" {
		return artists
	}

	q := strings.ToLower(query)
	out := make([]Artist, 0, len(artists))

	for _, a := range artists {
		if strings.Contains(strings.ToLower(a.Name), q) {
			out = append(out, a)
		}
	}
	return out
}

func main() {
	mux := http.NewServeMux()

	// ========== ROUTES API ==========
	// Toutes les routes API sous /api/* pour éviter conflit avec fichiers statiques
	mux.HandleFunc("/api/artists", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("search")

		artists, err := fetchArtists()
		if err != nil {
			log.Println("error fetchArtists:", err)
			http.Error(w, "error fetching artists", http.StatusInternalServerError)
			return
		}

		filtered := filterArtists(artists, query)

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(filtered); err != nil {
			log.Println("error encode:", err)
		}
	})

	// ========== FICHIERS STATIQUES ==========
	// Serveur de fichiers statiques depuis la racine du projet
	fs := http.FileServer(http.Dir("."))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Route principale : servir index.html
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			http.ServeFile(w, r, "index.html")
			return
		}

		// Route artist : servir artist.html
		if r.URL.Path == "/artist" || r.URL.Path == "/artist.html" {
			http.ServeFile(w, r, "artist.html")
			return
		}

		// Éviter de servir les fichiers Go et git
		if strings.HasSuffix(r.URL.Path, ".go") || strings.Contains(r.URL.Path, ".git") {
			http.NotFound(w, r)
			return
		}

		// Servir tous les autres fichiers statiques (CSS, JS, images, etc.)
		fs.ServeHTTP(w, r)
	})

	log.Println("========================================")
	log.Println("Serveur Groupie Tracker démarré")
	log.Println("URL: http://localhost:8080")
	log.Println("API: http://localhost:8080/api/artists")
	log.Println("Fichiers statiques servis depuis: .")
	log.Println("========================================")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
