package main

import (
	"encoding/json"
	"fmt"
	"io"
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

type Relation struct {
	Id        int                 `json:"id"`
	Relations map[string][]string `json:"RelationLocations"`
}

type Date struct {
	Id             int                 `json:"id"`
	DatesLocations map[string][]string `json:"DatesLocations"`
}

type Lieux struct {
	Id             int                 `json:"id"`
	DatesLocations map[string][]string `json:"LieuxLocations"`
}

// artistes
func HandlerArtistes() ([]Artist, error) {
	url := "https://groupietrackers.herokuapp.com/api/artists"

	response, err := http.Get(url)
	if err != nil {
		fmt.Println("Erreur lors de la requête HTTP :", err)
		return nil, err

	}

	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println("Erreur lors de la lecture de la réponse :", err)
		return nil, err
	}

	fmt.Println(string(body))

	//decoage json

	var artists []Artist
	if err := json.Unmarshal(body, &artists); err != nil {
		fmt.Println("Erreur lors du décodage JSON :", err)
		return nil, err
	}

	return artists, nil
}

// lieux
func HandlerLieu() {
	url := "https://groupietrackers.herokuapp.com/api/locations"

	response, err := http.Get(url)
	if err != nil {
		fmt.Println("Erreur lors de la requête HTTP :", err)
		return

	}

	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println("Erreur lors de la lecture de la réponse :", err)
		return
	}

	fmt.Println(string(body))
	//decoage json
	var lieu []Lieux
	if err := json.Unmarshal(body, &lieu); err != nil {
		fmt.Println("Erreur lors du décodage JSON :", err)
		return
	}

	for _, rel := range lieu {
		fmt.Printf("ID: %d, Relations: %s\n", rel.Id, rel.DatesLocations)
	}
}

// dates
func HandlerDate() {
	url := "https://groupietrackers.herokuapp.com/api/dates"

	response, err := http.Get(url)
	if err != nil {
		fmt.Println("Erreur lors de la requête HTTP :", err)
		return
	}

	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println("Erreur lors de la lecture de la réponse :", err)
		return
	}

	fmt.Println(string(body))
	//decoage json
	var date []Date
	if err := json.Unmarshal(body, &date); err != nil {
		fmt.Println("Erreur lors du décodage JSON :", err)
		return
	}

	for _, rel := range date {
		fmt.Printf("ID: %d, Relations: %s\n", rel.Id, rel.DatesLocations)
	}

}

// relations
func HandlerRelation() {

	url := "https://groupietrackers.herokuapp.com/api/relation"
	response, err := http.Get(url)
	if err != nil {
		fmt.Println("Erreur lors de la requête HTTP :", err)
		return

	}

	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println("Erreur lors de la lecture de la réponse :", err)
		return
	}

	fmt.Println(string(body))
	// Décodage JSON
	var relation []Relation
	if err := json.Unmarshal(body, &relation); err != nil {
		fmt.Println("Erreur lors du décodage JSON :", err)
		return
	}

	for _, rel := range relation {
		fmt.Printf("ID: %d, Relations: %s\n", rel.Id, rel.Relations)
	}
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

		artists, err := HandlerArtistes()
		if err != nil {
			log.Println("error HandlerArtistes:", err)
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
