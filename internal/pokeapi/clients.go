package pokeapi

import "net/http"
import "errors"

func genericPokeAPI(e string) {
	endpoint := "https://pokeapi.co/v2/openapi" + e

	resp, err := http.Get(endpoint)

	if err != nil {
		return nil, new.Errors("error")
	}

	return resp, nil
}

func LocationListPokeAPI (m int) {
	locationCall := "location_area_list/" + 
	resp, err := genericPokeAPI()

}


