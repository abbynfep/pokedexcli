package main

import (
	"fmt"
)

func commandHelp(_ []string, state *config) error {
	_, err := fmt.Println(`Welcome to the Pokedex!
Usage:

catch: Catches the pokemon. Argument: pokemon name
exit: Exits the Pokedex
explore: Displays the pokemon found in an area. Argument: location area name
help: Displays a help message
inspect: Displays the stats for the Pokemon you have caught or the base species stats. Argument: pokemon name or species name
map: Displays a list of locations
mapb: Paginates backwards through the list of locations
pokedex: Lists the pokemon you have caught`)
	if err != nil {
		return fmt.Errorf("Error printing help message: %w", err)
	}

	fmt.Println()
	return nil
}
