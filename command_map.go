package main

import "github.com/mickcampbell/pogo_expanded_pokedex/internal/pokeapi"

import "fmt"

func commandMap(c *configState) error {
	// fmt.Printf("Next Locations in Pokemon\n")

	err := mapCaller(c, "next")

	if err != nil {
		return err
	}

	return nil
}

func commandMapb(c *configState) error {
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
	loc, err := pokeapi.LocationListPokeAPI(m)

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