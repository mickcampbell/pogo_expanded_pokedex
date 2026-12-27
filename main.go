package main

import (
	"github.com/mickcampbell/pogo_expanded_pokedex/internal/pokeapi"
	"time"
)

func main() {
	c := &configState{}
	c.commands = getCommand()
	c.apiClient = pokeapi.NewClient(5 * time.Minute)
	c.pokedex = map[string]pokemon{}

    startRepl(c)
}