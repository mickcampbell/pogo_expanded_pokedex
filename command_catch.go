package main

import (
	"github.com/mickcampbell/pogo_expanded_pokedex/internal/pokeapi"
	"fmt"
	"math/rand"
)

func commandCatch(c *configState, arguements ...string) error {

	if len(arguements) == 0 {
		return fmt.Errorf("No pokemon specified to catch")
	}

	if len(arguements) > 1 {
		return fmt.Errorf("Too many pokemon specified to catch")
	}

	pokemonLookup, err := pokeapi.PokemonEntryPokeAPI(c.apiClient, arguements[0])

	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", arguements[0])

	catchingPokemon := pokemon{
		name: pokemonLookup.Name,
		baseexp: pokemonLookup.BaseExp,
		// stats: struct{
		// 	HP		int
		// 	Atk		int
		// 	Def		int
		// 	SpAtk	int
		// 	SpDef 	int
		// 	Speed	int
		// }{
		// 	HP: pokemonLookup.Stats.HP,
		// 	Atk: pokemonLookup.Stats.Atk,
		// 	Def: pokemonLookup.Stats.Def,
		// 	SpAtk: pokemonLookup.Stats.SpAtk,
		// 	SpDef: pokemonLookup.Stats.SpDef,
		// 	Speed: pokemonLookup.Stats.Speed,
		// },
	}


	// add catch math here

	const skill = 50

	roll := rand.Intn(catchingPokemon.baseexp + skill)
	caughtMath := roll < skill

	// dex check
	_, hasSeen := c.pokedex[catchingPokemon.name]
	hasCaught := c.pokedex[catchingPokemon.name].caught


	if caughtMath {
		if !hasCaught || !hasSeen {
			catchingPokemon.caught = true
			catchingPokemon.height = pokemonLookup.Height
			catchingPokemon.weight = pokemonLookup.Weight
			catchingPokemon.stats.HP = pokemonLookup.Stats.HP
			catchingPokemon.stats.Atk = pokemonLookup.Stats.Atk
			catchingPokemon.stats.Def = pokemonLookup.Stats.Def
			catchingPokemon.stats.SpAtk = pokemonLookup.Stats.SpAtk
			catchingPokemon.stats.SpDef = pokemonLookup.Stats.SpDef
			catchingPokemon.stats.Speed = pokemonLookup.Stats.Speed
			catchingPokemon.types = pokemonLookup.Types
			c.pokedex[catchingPokemon.name] = catchingPokemon
		}
		fmt.Printf("%s was caught!\n", catchingPokemon.name)
	} else {
		if !hasSeen {
			c.pokedex[catchingPokemon.name] = catchingPokemon
		}
		fmt.Printf("%s escaped!\n", catchingPokemon.name)
	}

	

	return nil
}
