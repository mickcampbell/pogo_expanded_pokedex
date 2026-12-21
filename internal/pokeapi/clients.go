package pokeapi

import "net/http"
import "fmt"
import "io"
import "encoding/json"

func genericPokeAPI(e string) (*http.Response, error) {
	resp, err := http.Get(e)

	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	return resp, nil
}

func LocationListPokeAPI (m *string) (LocationAreaResponse, error) {
	var locationCall string

	if m != nil {
		locationCall = *m
	} else {
		locationCall = "https://pokeapi.co/api/v2/location-area/"
	}

	resp, err := genericPokeAPI(locationCall)

	if err != nil {
		return LocationAreaResponse{}, fmt.Errorf("error reading request: %w", err)
	}

	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	var locations locationArea
	if err := json.Unmarshal(data, &locations); err != nil {
		return LocationAreaResponse{}, err
	}

	var locationResponse LocationAreaResponse
	locationResponse.Next = locations.Next
	locationResponse.Prev = locations.Previous

	for _, loc := range locations.Results {
		locationResponse.Names = append(locationResponse.Names, loc.Name)
	}

	return locationResponse, nil

}


