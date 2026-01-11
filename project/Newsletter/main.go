package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Subscriber struct {
	Email     string    `json:"email"`
	Artists   []string  `json:"artists"`
	CreatedAt time.Time `json:"created_at"`
}

type App struct {
	mu          sync.Mutex
	subscribers []Subscriber
	dataFile    string
	tmpl        *template.Template
	artists     []string
}

func NewApp(dataFile string, tmplDir string) (*App, error) {
	// load templates
	tmpl, err := template.ParseGlob(filepath.Join(tmplDir, "*.html"))
	if err != nil {
		return nil, err
	}

	a := &App{
		dataFile: dataFile,
		tmpl:     tmpl,
		artists: []string{
			// Liste adapte avec tes artistes réels
			"Artist A",
			"Artist B",
			"Artist C",
			"Artist D",
			"Artist E",
			"Artist F",
			"Artist G",
			"Artist H",
			"Artist I",
			"Artist J",
		},
	}

	// charger subscribers existants si fichier présent
	if err := a.load(); err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
	}
	return a, nil
}

func (a *App) load() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	f, err := os.Open(a.dataFile)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewDecoder(f).Decode(&a.subscribers)
}

func (a *App) save() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	tmp := a.dataFile + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(a.subscribers); err != nil {
		f.Close()
		return err
	}
	f.Close()
	return os.Rename(tmp, a.dataFile)
}

func (a *App) ServeHTTP() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/subscribe", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			// affiche le formulaire
			data := map[string]interface{}{
				"Artists": a.artists,
			}
			if err := a.tmpl.ExecuteTemplate(w, "subscribe.html", data); err != nil {
				http.Error(w, "Template error", http.StatusInternalServerError)
			}
		case http.MethodPost:
			// traiter l'abonnement
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Invalid form", http.StatusBadRequest)
				return
			}
			email := r.FormValue("email")
			selected := r.Form["artist"] // multiple values

			// validation basique
			if email == "" {
				http.Error(w, "Email required", http.StatusBadRequest)
				return
			}
			if len(selected) != 5 {
				http.Error(w, "Vous devez sélectionner  5 artistes.", http.StatusBadRequest)
				return
			}

			// (optionnel) filtrer les valeurs pour s'assurer qu'elles viennent de la liste
			valid := make([]string, 0, len(selected))
			allowed := make(map[string]bool)
			for _, aName := range a.artists {
				allowed[aName] = true
			}
			for _, s := range selected {
				if allowed[s] {
					valid = append(valid, s)
				}
			}
			if len(valid) != 5 {
				http.Error(w, "Sélection invalide.", http.StatusBadRequest)
				return
			}

			sub := Subscriber{
				Email:     email,
				Artists:   valid,
				CreatedAt: time.Now().UTC(),
			}

			// sauvegarder
			a.mu.Lock()
			a.subscribers = append(a.subscribers, sub)
			a.mu.Unlock()

			if err := a.save(); err != nil {
				log.Printf("save error: %v", err)
				http.Error(w, "Erreur serveur", http.StatusInternalServerError)
				return
			}

			// Optionnel : envoyer un mail de confirmation (voir commentaire en dessous)

			// afficher merci
			data := map[string]interface{}{
				"Email":   sub.Email,
				"Artists": sub.Artists,
			}
			if err := a.tmpl.ExecuteTemplate(w, "Thanks.html", data); err != nil {
				http.Error(w, "Template error", http.StatusInternalServerError)
			}
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func main() {
	app, err := NewApp("subscribers.json", "Template")
	if err != nil {
		log.Fatalf("failed to init app: %v", err)
	}
	app.ServeHTTP()
}
