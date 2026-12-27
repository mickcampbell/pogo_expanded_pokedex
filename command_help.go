package main

import "fmt"

func commandHelp(c *configState, arguements ...string) error {

	if len(arguements) > 0 {
		return fmt.Errorf("Too many arguements for Help")
	}

	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")

	for _, cmd := range getCommand() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}