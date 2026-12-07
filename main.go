package main

import (
	"time"

	"github.com/abbynfep/pokedexcli/pokecache"
)

func main() {
	state := config{
		commandRegistry:    commandRegistry,
		mapNextUrl:         "",
		mapPreviousUrl:     "",
		cache:              pokecache.NewCache(time.Minute * 5),
		keptPokemon:        make(map[string]Pokemon),
		pokemonSpeciesData: make(map[string]Pokemon),
	}
	startRepl(&state)
}
