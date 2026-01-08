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

// récupère tous les artistes depuis l'API groupie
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

// filtre les artistes par nom
func filterArtists(artists []Artist, query string) []Artist {
	if query == "" {
		return artists
	}

	q := strings.ToLower(query)
	var out []Artist

	for _, a := range artists {
		if strings.Contains(strings.ToLower(a.Name), q) {
			out = append(out, a)
		}
	}
	return out
}

func main() {
	mux := http.NewServeMux()

	// Routes API avec préfixe /api/ - PRIORITAIRE
	mux.HandleFunc("/api/artists", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("search")

		artists, err := fetchArtists()
		if err != nil {
			log.Println("error fetchArtists:", err)
			http.Error(w, "error fetching artists", http.StatusInternalServerError)
			return
		}

		filtered := filterArtists(artists, query)

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(filtered); err != nil {
			log.Println("error encode:", err)
		}
	})

	// Fichiers statiques (CSS, HTML, assets)
	staticFiles := http.FileServer(http.Dir("."))
	mux.Handle("/styles.css", staticFiles)
	mux.Handle("/artist.css", staticFiles)
	mux.Handle("/artist.html", staticFiles)
	mux.Handle("/assets/", staticFiles)

	// Route racine : sert explicitement index.html
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			http.ServeFile(w, r, "index.html")
			return
		}

		staticFiles.ServeHTTP(w, r)
	})

	log.Println("serveur sur http://localhost:8080")
	log.Println("fichiers statiques servis depuis:", ".")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
