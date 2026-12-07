package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const StartingUrl string = "https://pokeapi.co/api/v2/location-area/"

type LocationAreaResponse struct {
	Count    int
	Next     string
	Previous string
	Results  []LocationArea
}

type LocationArea struct {
	Name string
	Url  string
}

func commandMap(_ []string, state *config) error {
	var url string

	if state.mapNextUrl == "" {
		url = StartingUrl
	} else {
		url = state.mapNextUrl
	}

	if err := makeRequestToLocationAreaApi(url, state); err != nil {
		return err
	}

	fmt.Println()
	return nil
}

func commandMapB(_ []string, state *config) error {
	if state.mapPreviousUrl == "" {
		fmt.Println("You are on the first page")
		fmt.Println()
		return nil
	}

	url := state.mapPreviousUrl
	if err := makeRequestToLocationAreaApi(url, state); err != nil {
		return err
	}

	fmt.Println()
	return nil
}

func makeRequestToLocationAreaApi(url string, state *config) error {
	cachedValue, exists := state.cache.Get(url)
	var data = []byte{}

	if exists {
		data = cachedValue
	} else {
		resp, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("Error making request to location area endpoint: %w", err)
		}
		defer resp.Body.Close()

		data, err = io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("Error reading response body: %w", err)
		}

		// Cache it for later
		state.cache.Add(url, data)
	}

	var locationAreaResult LocationAreaResponse
	if err := json.Unmarshal(data, &locationAreaResult); err != nil {
		return fmt.Errorf("Error unmarshaling location area response: %w", err)
	}

	for _, locationAreaData := range locationAreaResult.Results {
		fmt.Println(locationAreaData.Name)
	}
	state.mapNextUrl = locationAreaResult.Next
	state.mapPreviousUrl = locationAreaResult.Previous

	return nil
}
