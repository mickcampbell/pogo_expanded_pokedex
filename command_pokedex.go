package main

import (
	"fmt"
)

func commandPokedex(c *configState, arguements ...string) error {

	if len(arguements) > 0 {
		return fmt.Errorf("Too many arguements for Pokedex")
	}

	fmt.Printf("Your Pokedex:\n")
	for _, pokemon := range c.pokedex {
		if pokemon.caught {
			fmt.Printf("  -%s\n", pokemon.name)
		}
	}

	return nil
}