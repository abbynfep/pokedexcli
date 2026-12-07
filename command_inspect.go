package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

var UNKNOWN string = "unknown"

func commandInspect(pokemonList []string, state *config) error {
	if err := validateInspectArguments(pokemonList); err != nil {
		return err
	}

	pokemonName := pokemonList[0]

	var pokemonInfo Pokemon
	keptPokemonInfo, keptOk := state.keptPokemon[pokemonName]
	seenPokemonInfo, seenOk := state.pokemonSpeciesData[pokemonName]

	if keptOk {
		pokemonInfo = keptPokemonInfo
	} else if seenOk {
		pokemonInfo = seenPokemonInfo
	} else {
		fmt.Printf("You have not seen the %s pokemon yet\n", pokemonName)
		fmt.Println()
		return nil
	}

	fmt.Printf(`Name: %s
Base experience: %s
`,
		pokemonInfo.Name,
		orUnknown(strconv.Itoa(pokemonInfo.BaseExperience)),
	)
	printSize(
		pokemonInfo.Height,
		pokemonInfo.Weight,
	)
	printAbilities(pokemonInfo.Abilities)
	printHeldItems(pokemonInfo.HeldItems)
	printMoves(pokemonInfo.Moves)
	printSpecies(pokemonInfo.Species)
	printStats(pokemonInfo.Stats)
	printTypes(pokemonInfo.Types)

	fmt.Println()
	return nil
}

func validateInspectArguments(pokemonList []string) error {
	// You can only specify one pokemon
	if len(pokemonList) == 0 {
		return errors.New("Error: Please specify location to explore")
	} else if len(pokemonList) > 1 {
		return errors.New("Error: Please only specify one location to explore")
	}
	return nil
}

func printSize(height, weight int) {
	fmt.Printf(`Size:
  Height: %s
  Weight: %s
`,
		displayAsCm(height),
		displayHgAsKg(weight),
	)
}

func printAbilities(abilities []Abilities) {
	visibleAbilities := make([]Abilities, 0, len(abilities))
	hiddenAbilities := make([]Abilities, 0, len(abilities))

	// Sort into slices by visibility
	for _, ability := range abilities {
		if ability.IsHidden {
			hiddenAbilities = append(hiddenAbilities, ability)
		} else {
			visibleAbilities = append(visibleAbilities, ability)
		}
	}

	if len(visibleAbilities) == 0 {
		fmt.Println("Visible Abilities: None")
	} else {
		fmt.Println("Visible Abilities:")

		for _, visibleAbility := range visibleAbilities {
			fmt.Println("  - " + visibleAbility.Ability.Name)
		}
	}

	if len(hiddenAbilities) == 0 {
		fmt.Println("Hidden Abilities: None")
	} else {
		fmt.Println("Hidden Abilities:")

		for _, hiddenAbility := range hiddenAbilities {
			fmt.Println("  - " + hiddenAbility.Ability.Name)
		}
	}
}

func printHeldItems(heldItems []HeldItem) {
	if len(heldItems) == 0 {
		fmt.Println("Held Items: None")
		return
	}

	fmt.Println("Held Items:")

	for _, item := range heldItems {
		fmt.Println("  - " + item.Item.Name)
	}
}

func printMoves(moves []Move) {
	if len(moves) == 0 {
		fmt.Println("Moves: None")
		return
	}

	slices.SortFunc(moves, func(a, b Move) int {
		if a.Move.Name < b.Move.Name {
			return -1
		} else {
			return 1
		}
	},
	)

	fmt.Println("Moves:")

	for _, move := range moves {
		fmt.Println("  - " + move.Move.Name)
	}
}

func printSpecies(species NamedResource) {
	fmt.Println("Species:", species.Name)
}

func printStats(stats []Stat) {
	if len(stats) == 0 {
		fmt.Println("Base Stats: None")
		return
	}

	fmt.Println("Stats:")

	for _, stat := range stats {
		fmt.Printf("  - %s:\n", stat.Stat.Name)
		fmt.Printf("    - Base stat: %d\n", stat.BaseStat)
		fmt.Printf("    - Effort points (EV): %d\n", stat.Effort)
	}
}

func printTypes(types []Type) {
	if len(types) == 0 {
		fmt.Println("Types: None")
		return
	}

	fmt.Println("Types:")
	for _, typeStruct := range types {
		fmt.Println("  -", typeStruct.Type.Name)
	}
}

func displayAsCm(decimeters int) string {
	if decimeters == 0 {
		return UNKNOWN
	}

	centimeters := decimeters * 10
	return strconv.Itoa(centimeters) + " cm"
}

func displayHgAsKg(hectograms int) string {
	if hectograms == 0 {
		return UNKNOWN
	}

	kilograms := float64(hectograms) / 10
	return strconv.FormatFloat(kilograms, 'f', 2, 64) + " " + "kg"
}

func orUnknown(stat string) string {
	if stat == "" {
		return UNKNOWN
	} else {
		return stat
	}
}
