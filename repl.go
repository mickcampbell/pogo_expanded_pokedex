package main

import (
	"github.com/mickcampbell/pogo_expanded_pokedex/internal/pokeapi"
	"strings"
	"bufio"
	"os"
	"fmt"
)

type configState struct {
	commands	map[string]cliCommand
	apiClient	*pokeapi.Client
	pokedex		map[string]pokemon
	mapNext		*string
	mapPrev		*string

}

type cliCommand struct {
	name			string
	description		string
	callback		func(c *configState, arguements ...string) error
}

type pokemon struct {
	name	string
	baseexp	int
	caught	bool
	height	int
	weight	int
	types	[]string
	stats	struct {
		HP		int
		Atk		int
		Def		int
		SpAtk	int
		SpDef	int
		Speed	int
	}
}

func getCommand() map[string]cliCommand {
	return map[string]cliCommand {
		"help": {
			name:			"help",
			description:	"How to use the Pokedex",
			callback:		commandHelp,
		},
		"pokedex": {
			name:			"pokedex",
			description:	"List the contents of your Pokedex",
			callback:		commandPokedex,
		},
		"map": {
			name:			"map",
			description:	"List of next locations in the Pokemon world",
			callback:		commandMap,
		},
		"mapb": {
			name:			"mapb",
			description:	"List of previous locations the Pokemon world",
			callback:		commandMapb,
		},
		"explore": {
			name:			"explore",
			description:	"List the Pokemon available in the area",
			callback:		commandExplore,
		},
		"catch": {
			name:			"catch",
			description:	"Try and catch a Pokemon",
			callback:		commandCatch,
		},
		"inspect": {
			name:			"catch",
			description:	"Inspect a Pokemon that you have seen or caught",
			callback:		commandInspect,
		},
		"exit": {
			name:			"exit",
			description:	"Exit the Pokedex",
			callback:		commandExit,
		},
	}
}

func cleanInput(text string) []string {
	
	cleanString := strings.Fields(strings.ToLower(text))

	return cleanString
}

func startRepl(c *configState) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		scanner.Scan()
		input := scanner.Text()

		cleanScanner := cleanInput(input)

		if len(cleanScanner) == 0 {
			continue
		}

		// fmt.Printf("Your command was: %s\n", cleanScanner[0])

		cmd, exists := getCommand()[cleanScanner[0]]
		if exists {
			arguements := cleanScanner[1:]
			err := cmd.callback(c, arguements...)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

