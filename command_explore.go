package main

import (
	"github.com/mickcampbell/pogo_expanded_pokedex/internal/pokeapi"
	"fmt"
)

func commandExplore(c *configState, arguements ...string) error {

	if len(arguements) == 0 {
		return fmt.Errorf("No area to explore")
	}
	
	list, err := pokeapi.PokemonAreaListPokeAPI(c.apiClient, arguements[0])

	if err != nil {
		return err
	}

	for _, pokemon := range (list.Names) {
		fmt.Printf("%s\n", pokemon)
	}

	return nil
}