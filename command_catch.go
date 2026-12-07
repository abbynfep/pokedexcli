package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
)

type Pokemon struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	// The base experience gained for defeating this Pokemon.
	BaseExperience int `json:"base_experience"`
	// In decimetres
	Height int `json:"height"`
	// In hectograms
	Weight int `json:"weight"`
	// A list of abilities this Pokemon could potentially have.
	Abilities []Abilities `json:"abilities"`
	// A list of items this Pokemon may be holding when encountered.
	HeldItems []HeldItem `json:"held_items"`
	// A list of moves this Pokemon can learn
	Moves []Move `json:"moves"`
	// The species this Pokemon belongs to.
	Species NamedResource `json:"species"`
	// A list of base stat values for this Pokemon
	Stats []Stat `json:"stats"`
	// A list of details showing types this Pokemon has.
	Types []Type `json:"types"`
}

type NamedResource struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Abilities struct {
	IsHidden bool          `json:"is_hidden"`
	Ability  NamedResource `json:"ability"`
}

type HeldItem struct {
	Item Item `json:"item"`
}

type Item struct {
	NamedResource
}

type Move struct {
	Move NamedResource
}

type Stat struct {
	// The base value of the stat.
	BaseStat int `json:"base_stat"`
	// The effort points (EV) the Pokemon has in the stat.
	Effort int           `json:"effort"`
	Stat   NamedResource `json:"stat"`
}

type Type struct {
	Type NamedResource `json:"type"`
}

func commandCatch(pokemonList []string, state *config) error {
	// Validate arguments
	if err := validateCatchArguments(pokemonList); err != nil {
		return err
	}

	pokemonName := strings.ToLower(pokemonList[0])
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	// Call the pokemon API about the pokemon
	pokemon, err := getPokemon(pokemonName, state)
	if err != nil {
		return err
	}

	// Give the user a chance to catch the Pokemon using the math/rand package and the pokemon's base experience
	// The higher the experience, the harder to catch
	// Highest experience in the API is 608
	baseExperience := pokemon.BaseExperience
	experienceMaximum := 700
	chanceToCatch := rand.Intn(experienceMaximum)

	if chanceToCatch >= baseExperience {
		fmt.Printf("%s was caught!\n", pokemon.Name)

		chosenName, err := namePokemon(pokemon, state)
		if err != nil {
			return err
		}
		pokemon.Name = chosenName

		fmt.Printf("%s added to pokedex!\n", chosenName)

		// Add the pokemon to the user's pokedex. Keyed by its name
		state.keptPokemon[chosenName] = pokemon
		// Add it to the list of species already seen.
		state.pokemonSpeciesData[pokemon.Species.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	fmt.Println()
	return nil
}

func validateCatchArguments(pokemonList []string) error {
	// You can only specify one pokemon
	if len(pokemonList) == 0 {
		return errors.New("Error: Please specify location to explore")
	} else if len(pokemonList) > 1 {
		return errors.New("Error: Please only specify one location to explore")
	}
	return nil
}

func getPokemon(pokemonName string, state *config) (Pokemon, error) {
	var pokemon Pokemon

	// Check cache
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName
	cachedResponse, existed := state.cache.Get(url)

	var bytesBuffer []byte

	if existed {
		bytesBuffer = cachedResponse
	} else {
		// Call the pokemon API about the pokemon
		resp, err := http.Get(url)
		if err != nil {
			return pokemon, fmt.Errorf("Error making request to retrieve Pokemon: %w", err)
		}

		if resp.StatusCode > 299 {
			return pokemon, fmt.Errorf("Non-200 response to retrieving Pokemon: %d", resp.StatusCode)
		}

		bytesBuffer, err = io.ReadAll(resp.Body)
		if err != nil {
			return pokemon, fmt.Errorf("Error reading response into bytes buffer: %w", err)
		}

		state.cache.Add(url, bytesBuffer)
	}

	var pokemonApiData Pokemon
	if err := json.Unmarshal(bytesBuffer, &pokemonApiData); err != nil {
		// Don't want to cache a bad response
		state.cache.Delete(url)
		return pokemon, fmt.Errorf("Error parsing retrieving pokemon data: %w", err)
	}

	return pokemonApiData, nil
}

func namePokemon(pokemon Pokemon, state *config) (string, error) {
	var name string
	scanner := bufio.NewScanner(os.Stdin)

	for true {
		fmt.Print("Give it a name > ")
		_ = scanner.Scan()
		input := strings.TrimSpace(scanner.Text())

		if err := scanner.Err(); err != nil {
			return name, fmt.Errorf("Error with the scanner: %w", err)
		}

		if input == "" {
			name = pokemon.Name
		} else {
			name = input
		}

		_, ok := state.keptPokemon[name]
		if ok {
			fmt.Println("Name already taken. Please try again.")
		} else {
			return name, nil
		}
	}
	return name, nil
}
