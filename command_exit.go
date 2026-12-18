package main

import "fmt"
import "os"
// import "errors"

func commandExit() error {
	fmt.Printf("Closing the Pokedex... Goodbye!\n")

	os.Exit(0)

	return nil
}