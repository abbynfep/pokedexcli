package main

import (
	"errors"
	"fmt"
	"os"
)

func commandExit(_ []string, state *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return errors.New("Error exiting")
}
