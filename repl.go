package main

import "strings"
import "bufio"
import "os"
import "fmt"

type configState struct {
	commands	map[string]cliCommand
	mapNext		*string
	mapPrev		*string

}

type cliCommand struct {
	name			string
	description		string
	callback		func(c *configState) error
}

func getCommand() map[string]cliCommand {
	return map[string]cliCommand {
		"help": {
			name:			"help",
			description:	"How to use the Pokedex",
			callback:		commandHelp,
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
			err := cmd.callback(c)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

