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

// Récupère tous les artistes depuis l'API groupie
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

// Filtre les artistes par nom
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

	// 1) API - prioritaire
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

	// 2) Statique - sert TOUT depuis le dossier du projet
	// Important: tes chemins HTML doivent idéalement être en absolu:
	// /styles.css, /assets/img/interface.png, etc.
	static := http.FileServer(http.Dir("."))

	// 3) Route racine: force / -> index.html (et /index.html aussi)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// si on arrive sur / ou /index.html, on sert index.html
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			http.ServeFile(w, r, "index.html")
			return
		}

		// sinon, on laisse le serveur statique gérer (css, assets, artist.html, etc.)
		static.ServeHTTP(w, r)
	})

	log.Println("serveur sur http://localhost:8080")
	log.Println("statique servi depuis: .")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
