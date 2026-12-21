package main

import "fmt"
import "os"

func commandExit(c *configState) error {
	fmt.Printf("Closing the Pokedex... Goodbye!\n")

	os.Exit(0)

	return nil
}