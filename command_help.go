package main

import "fmt"

func commandHelp(c *configState) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")

	for _, cmd := range getCommand() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}