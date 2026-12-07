package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/abbynfep/pokedexcli/pokecache"
)

type config struct {
	commandRegistry map[string]cliCommand
	mapNextUrl      string
	mapPreviousUrl  string
	cache           pokecache.Cache
	// Separate maps for pokemon that are currently in your posession
	// and pokemon that you have caught before so your pokemon can change
	// but the base stats of the species remain the same.
	keptPokemon        map[string]Pokemon
	pokemonSpeciesData map[string]Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func([]string, *config) error
}

var commandRegistry = map[string]cliCommand{
	"catch": {
		name:        "catch",
		description: "Catches a pokemon. Argument: name of pokemon",
		callback:    commandCatch,
	},
	"explore": {
		name:        "explore",
		description: "Lists pokemon in the area. Argument: location-area name",
		callback:    commandExplore,
	},
	"exit": {
		name:        "exit",
		description: "Exit the pokedex",
		callback:    commandExit,
	},
	"help": {
		name:        "help",
		description: "Print a message for how to use the pokedex CLI",
		callback:    commandHelp,
	},
	"inspect": {
		name:        "inspect",
		description: "Displays the stats for the Pokemon if you have seen it before. Argument: pokemon name",
		callback:    commandInspect,
	},
	"map": {
		name:        "map",
		description: "Lists location areas where you can find pokemon",
		callback:    commandMap,
	},
	"mapb": {
		name:        "mapb",
		description: "Lists location areas that you saw previously",
		callback:    commandMapB,
	},
	"pokedex": {
		name:        "pokedex",
		description: "Lists the pokemon you have caught",
		callback:    commandPokedex,
	},
}

func startRepl(state *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for true {
		fmt.Print("Pokedex > ")
		_ = scanner.Scan()
		input := scanner.Text()

		if err := scanner.Err(); err != nil {
			fmt.Println("Error with the scanner: %w", err)
		}

		cleaned := cleanInput(input)
		if len(cleaned) > 0 {
			handler, ok := state.commandRegistry[cleaned[0]]
			if !ok {
				fmt.Println("Unknown command")
			} else {
				err := handler.callback(cleaned[1:], state)
				if err != nil {
					fmt.Println("Error calling callback:", err)
				}
			}
		}
	}
}

func cleanInput(text string) []string {
	lowercase := strings.ToLower(text)
	result := strings.Fields(lowercase)

	return result
}
