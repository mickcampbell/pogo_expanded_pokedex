package main

import (
	"fmt"
)

func commandInspect(c *configState, arguements ...string) error {

	if len(arguements) == 0 {
		return fmt.Errorf("No pokemon specified to inspect")
	}

	if len(arguements) > 1 {
		return fmt.Errorf("Too many pokemon specified to inspect")
	}

	inspectedPokemon, hasSeen := c.pokedex[arguements[0]]

	if !hasSeen {
		return fmt.Errorf("You have not seen a %s\n", arguements[0])
	}

	if inspectedPokemon.caught {
		fmt.Printf("Name: %s\n",inspectedPokemon.name)
		fmt.Printf("Height: %v\n",inspectedPokemon.height)
		fmt.Printf("Weight: %v\n",inspectedPokemon.weight)
		fmt.Printf("Stats:\n  -hp: %v\n  -atk: %v\n  -def: %v\n  -spatk: %v\n  -spdef: %v\n  -speed: %v\n",inspectedPokemon.stats.HP,inspectedPokemon.stats.Atk,inspectedPokemon.stats.Def,inspectedPokemon.stats.SpAtk,inspectedPokemon.stats.SpDef,inspectedPokemon.stats.Speed)
		fmt.Printf("Types:\n")
		for i := 0; i < len(inspectedPokemon.types); i++ {
			fmt.Printf("  - %s\n",inspectedPokemon.types[i])
		}
	}

	return nil
}