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
	Id             int                 `json:"id"`
	Name           string              `json:"name"`
	Image          string              `json:"image"`
	Members        []string            `json:"members"`
	CreationDate   int                 `json:"creationDate"`
	FirstAlbum     string              `json:"firstAlbum"`
	Locations      string              `json:"locations"`
	ConcertDates   string              `json:"concertDates"`
	Relations      string              `json:"relations"`
	DatesLocations map[string][]string `json:"datesLocations,omitempty"`
}

type Relation struct {
	Id             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type Date struct {
	Id    int      `json:"id"`
	Dates []string `json:"dates"`
}

type Lieux struct {
	Id        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}

// pour lire les index d'api
type RelationWrapper struct {
	Index []Relation `json:"index"`
}

type DateWrapper struct {
	Index []Date `json:"index"`
}

type LieuxWrapper struct {
	Index []Lieux `json:"index"`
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

	// Fetch relations for each artist
	for i := range artists {
		relUrl := fmt.Sprintf("https://groupietrackers.herokuapp.com/api/relation/%d", artists[i].Id)
		relResp, err := http.Get(relUrl)
		if err != nil {
			fmt.Println("Erreur lors du fetch relation:", err)
			continue
		}
		relBody, err := io.ReadAll(relResp.Body)
		relResp.Body.Close()
		if err != nil {
			fmt.Println("Erreur lecture relation body:", err)
			continue
		}
		var rel Relation
		if err := json.Unmarshal(relBody, &rel); err != nil {
			fmt.Println("Erreur décodage relation:", err)
			continue
		}
		artists[i].DatesLocations = rel.DatesLocations
	}

	return artists, nil
}

// lieux
func HandlerLieu() ([]Lieux, error) {
	url := "https://groupietrackers.herokuapp.com/api/locations"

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
	//decodage json
	var wrapper LieuxWrapper
	if err := json.Unmarshal(body, &wrapper); err != nil {
		fmt.Println("Erreur lors du décodage JSON :", err)
		return nil, err
	}

	for _, rel := range wrapper.Index {
		fmt.Printf("ID: %d, Locations: %s\n", rel.Id, rel.Locations)
	}
	return wrapper.Index, nil
}

// dates
func HandlerDate() ([]Date, error) {
	url := "https://groupietrackers.herokuapp.com/api/dates"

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
	//decodage json
	var wrapper DateWrapper
	if err := json.Unmarshal(body, &wrapper); err != nil {
		fmt.Println("Erreur lors du décodage JSON :", err)
		return nil, err
	}

	for _, rel := range wrapper.Index {
		fmt.Printf("ID: %d, Dates: %s\n", rel.Id, rel.Dates)
	}
	return wrapper.Index, nil
}

// relations
func HandlerRelation() ([]Relation, error) {

	url := "https://groupietrackers.herokuapp.com/api/relation"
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
	// Décodage JSON
	var wrapper RelationWrapper
	if err := json.Unmarshal(body, &wrapper); err != nil {
		fmt.Println("Erreur lors du décodage JSON :", err)
		return nil, err
	}

	for _, rel := range wrapper.Index {
		fmt.Printf("ID: %d, DatesLocations: %s\n", rel.Id, rel.DatesLocations)
	}
	return wrapper.Index, nil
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

	log.Println("Server started: http://localhost:8081")
	log.Fatal(http.ListenAndServe(":8081", mux))
}
