package main

import (
	"fmt"
	"os"
)

func commandExit(c *configState, arguements ...string) error {
	fmt.Printf("Closing the Pokedex... Goodbye!\n")

	os.Exit(0)

	return nil
}