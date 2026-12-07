package main

import "fmt"

func commandPokedex(_ []string, state *config) error {
	if len(state.keptPokemon) == 0 {
		fmt.Println("Your pokedex is empty. See what pokemon are around with 'explore' or catch a pokemon with 'catch'.")
		fmt.Println()
		return nil
	}

	fmt.Println("Your Pokedex:")

	for _, pokemon := range state.keptPokemon {
		fmt.Printf(" - %s the %s\n", pokemon.Name, pokemon.Species.Name)
	}

	fmt.Println()
	fmt.Printf("Caught pokemon: %d\n", len(state.keptPokemon))

	fmt.Println()
	return nil
}
