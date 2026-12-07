package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type locationAreaResponse struct {
	Id                     int
	Name                   string
	Game_index             int
	Encounter_method_rates []encounterMethodRate
	Location               location
	Names                  []name
	Pokemon_encounters     []pokemonEncounter
}

type encounterMethodRate struct {
}

type location struct {
}

type name struct {
}

type pokemonEncounter struct {
	Pokemon         pokemon
	Version_details []versionEncounterDetail
}

type pokemon struct {
	Name string
}

type versionEncounterDetail struct {
}

func commandExplore(locationAreas []string, state *config) error {
	if err := validateExploreArguments(locationAreas); err != nil {
		return err
	}

	// There should only be one location in the slice
	url := "https://pokeapi.co/api/v2/location-area/" + locationAreas[0]
	var dataBuffer []byte

	cachedValue, cached := state.cache.Get(url)
	if cached {
		dataBuffer = cachedValue
	} else {
		// Cache miss. Make an API call.
		resp, err := http.Get(url)
		if err != nil {
			return errors.New("Error making request to explore location-area")
		}

		dataBuffer, err = io.ReadAll(resp.Body)
		if err != nil {
			return errors.New("Error reading explore location-area response")
		}
		defer resp.Body.Close()

		if resp.StatusCode < 300 {
			state.cache.Add(url, dataBuffer)
		} else {
			return errors.New("Non-successful response returned location-area endpoint")
		}
	}

	var locationAreaData locationAreaResponse
	err := json.Unmarshal(dataBuffer, &locationAreaData)
	if err != nil {
		return errors.New("Error unmarshalling explore location-area reseponse")
	}

	for _, encounter := range locationAreaData.Pokemon_encounters {
		// Display the names of pokemon found
		fmt.Println(encounter.Pokemon.Name)
	}

	fmt.Println()
	return nil
}

func validateExploreArguments(locationAreas []string) error {
	if len(locationAreas) == 0 {
		return errors.New("Error: Please specify location to explore")
	} else if len(locationAreas) > 1 {
		return errors.New("Error: Please only specify one location to explore")
	}
	return nil
}
