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

	fs := http.FileServer(http.Dir("."))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		if path == "/" || path == "/index.html" {
			http.ServeFile(w, r, "index.html")
			return
		}

		if path == "/catalogue.html" {
			http.ServeFile(w, r, "catalogue.html")
			return
		}

		if path == "/artist.html" {
			http.ServeFile(w, r, "artist.html")
			return
		}

		if strings.HasSuffix(path, ".go") || strings.Contains(path, ".git") {
			http.NotFound(w, r)
			return
		}

		fs.ServeHTTP(w, r)
	})

	log.Println("Server started: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
