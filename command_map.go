package main

import (
	"github.com/mickcampbell/pogo_expanded_pokedex/internal/pokeapi"
	"fmt"
)

func commandMap(c *configState, arguements ...string) error {
	// fmt.Printf("Next Locations in Pokemon\n")

	if len(arguements) > 0 {
		return fmt.Errorf("Too many arguements for Map")
	}

	err := mapCaller(c, "next")

	if err != nil {
		return err
	}

	return nil
}

func commandMapb(c *configState, arguements ...string) error {

	if len(arguements) > 0 {
		return fmt.Errorf("Too many arguements for Map")
	}

	if c.mapPrev == nil {
		fmt.Printf("you're on the first page\n")
	} else {
		err := mapCaller(c, "prev")

		if err != nil {
			return err
		}

	}

	return nil
}

func mapCaller(c *configState, d string) error {
	var m *string
	if d == "next" {
		m = c.mapNext
	}
	if d == "prev" {
		m = c.mapPrev
	}
	loc, err := pokeapi.LocationListPokeAPI(c.apiClient, m)

	if err != nil {
		return err
	}

	c.mapNext = loc.Next
	c.mapPrev = loc.Prev

	for _, places := range (loc.Names) {
		fmt.Printf("%s\n", places)
	}

	return nil
}