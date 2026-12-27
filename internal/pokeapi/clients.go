package pokeapi

import (
	"github.com/mickcampbell/pogo_expanded_pokedex/internal/pokecache"
	"net/http"
	"fmt"
	"io"
	"encoding/json"
	"time"
)

type Client struct {
    cache *pokecache.Cache
    // maybe an http.Client too
}

func NewClient(interval time.Duration) *Client {
    return &Client{
        cache: pokecache.NewCache(interval),
    }
}

func genericPokeAPI(e string) (*http.Response, error) {
	resp, err := http.Get(e)

	if err != nil {
		resp.Body.Close()
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		resp.Body.Close()
    	return nil, fmt.Errorf("HTTP request failed: %s", resp.Status)
	}

	// Configure the below to move it out of each response
	// if err != nil {
	// 	return PokemonAreaResponse{}, fmt.Errorf("error reading request: %w", err)
	// }

	// defer resp.Body.Close()

	// data, err := io.ReadAll(resp.Body)
	// if err != nil {
	// 	return PokemonAreaResponse{}, err
	// }

	return resp, nil
}

func LocationListPokeAPI (api *Client, m *string) (LocationAreaResponse, error) {
	var locationCall string

	if m != nil {
		locationCall = *m
	} else {
		locationCall = "https://pokeapi.co/api/v2/location-area/"
	}

	cacheData, cacheOk := api.cache.Get(locationCall)
	var dataLocation []byte

	if cacheOk {
		dataLocation = cacheData
		fmt.Printf("Cache hit\n")  //Temp for testing
	} else {
		resp, err := genericPokeAPI(locationCall)
		fmt.Printf("API hit\n")  //Temp for testing

		if err != nil {
			return LocationAreaResponse{}, fmt.Errorf("error reading request: %w", err)
		}

		defer resp.Body.Close()

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return LocationAreaResponse{}, err
		}

		dataLocation = data		
	}


	var locations locationAreaCallResponse
	if err := json.Unmarshal(dataLocation, &locations); err != nil {
		return LocationAreaResponse{}, err
	}

	if !cacheOk {
		api.cache.Add(locationCall, dataLocation)
	}

	var locationResponse LocationAreaResponse
	locationResponse.Next = locations.Next
	locationResponse.Prev = locations.Previous

	for _, loc := range locations.Results {
		locationResponse.Names = append(locationResponse.Names, loc.Name)
	}

	return locationResponse, nil

}

func PokemonAreaListPokeAPI (api *Client, a string) (PokemonAreaResponse, error) {

	if a == "" {
		return PokemonAreaResponse{}, fmt.Errorf("No area selected")
	}

	pokemonAreaCall := "https://pokeapi.co/api/v2/location-area/" + a

	cacheData, cacheOk := api.cache.Get(pokemonAreaCall)
	var dataAreaList []byte

	if cacheOk {
		dataAreaList = cacheData
		// fmt.Printf("Cache hit\n")  //Temp for testing
	} else {
		resp, err := genericPokeAPI(pokemonAreaCall)
		// fmt.Printf("API hit\n")  //Temp for testing

		if err != nil {
			return PokemonAreaResponse{}, fmt.Errorf("error reading request: %w", err)
		}

		defer resp.Body.Close()

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return PokemonAreaResponse{}, err
		}

		dataAreaList = data		
	}


	var  pokemonAreaList pokemonAreaCallResponse
	if err := json.Unmarshal(dataAreaList, &pokemonAreaList); err != nil {
		return PokemonAreaResponse{}, err
	}

	if !cacheOk {
		api.cache.Add(pokemonAreaCall, dataAreaList)
	}

	var pokemonList PokemonAreaResponse
	for _, loc := range pokemonAreaList.Pokemon_Encounters {
		pokemonList.Names = append(pokemonList.Names, loc.Pokemon.Name)
	}

	return pokemonList, nil
} 


func PokemonEntryPokeAPI (api *Client, a string) (PokemonEntryResponse, error) {

	if a == "" {
		return PokemonEntryResponse{}, fmt.Errorf("No Pokemon selected")
	}

	pokemonEntryCall := "https://pokeapi.co/api/v2/pokemon/" + a

	cacheData, cacheOk := api.cache.Get(pokemonEntryCall)
	var dataPokemonEntry []byte

	if cacheOk {
		dataPokemonEntry = cacheData
		// fmt.Printf("Cache hit\n")  //Temp for testing
	} else {
		resp, err := genericPokeAPI(pokemonEntryCall)
		// fmt.Printf("API hit\n")  //Temp for testing

		if err != nil {
			return PokemonEntryResponse{}, fmt.Errorf("error reading request: %w", err)
		}

		defer resp.Body.Close()

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return PokemonEntryResponse{}, err
		}

		dataPokemonEntry = data		
	}


	var  pokemonEntryDetails pokemonEntryCallResponse
	if err := json.Unmarshal(dataPokemonEntry, &pokemonEntryDetails); err != nil {
		return PokemonEntryResponse{}, err
	}

	if !cacheOk {
		api.cache.Add(pokemonEntryCall, dataPokemonEntry)
	}



	pokemonEntry := PokemonEntryResponse{
		Name: pokemonEntryDetails.Name,
		BaseExp: pokemonEntryDetails.Base_Experience,
		Height: pokemonEntryDetails.Height,
		Weight: pokemonEntryDetails.Weight,
	}

	for _, typeValue := range pokemonEntryDetails.Types {
		pokemonEntry.Types = append(pokemonEntry.Types, typeValue.Type.Name)
	}

	//stats gathering
	for _, statsValue := range pokemonEntryDetails.Stats {
		switch statsValue.Stat.Name {
		case "hp":
			pokemonEntry.Stats.HP = statsValue.Base_Stat
		case "attack":
			pokemonEntry.Stats.Atk = statsValue.Base_Stat
		case "defense":
			pokemonEntry.Stats.Def = statsValue.Base_Stat
		case "special-attack":
			pokemonEntry.Stats.SpAtk = statsValue.Base_Stat
		case "special-defense":
			pokemonEntry.Stats.SpDef = statsValue.Base_Stat
		case "speed":
			pokemonEntry.Stats.Speed = statsValue.Base_Stat
		}
	}

	return pokemonEntry, nil
} 
