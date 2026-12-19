package main

import "github.com/mickcampbell/pogo_expanded_pokedex/internal/pokeapi"

func main() {
	c := &configState{
		mapRef = 1
	}
	c.commands = getCommand()

    startRepl(c)
}