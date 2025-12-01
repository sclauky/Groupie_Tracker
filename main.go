package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {

	// erreur artiste

	url := "https://groupietrackers.herokuapp.com/api/artists"
	response, err := http.Get(url) // envoie de la requête GET et return une reponse ou une erreur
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

	//erreur location

	{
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
	}

	// erreur dates

	{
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
	}
	//erreur relation
	{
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
	}

}
