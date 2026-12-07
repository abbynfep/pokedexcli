# POKEDEXCLI

This is a CLI of a Pokedex. You can explore maps and catch and add Pokemon to your Pokedex.

## Usage

Run the program with `go run .` in the root directory.

### Commands

- catch: Attempts to catch the pokemon. Argument: pokemon name
- exit: Exits the Pokedex
- explore: Displays the pokemon found in an area. Argument: location area name
- help: Displays a help message
- inspect: Displays the stats for the Pokemon you have caught or the base species stats. Argument: pokemon name or species name
- map: Displays a list of locations
- mapb: Paginates backwards through the list of locations
- pokedex: Lists the pokemon you have caught

## Development

To add a new command to the Pokedex CLI:
1. Create a function that executes the command in its own file in the root directory
  a. parameters: `*config`
  b. return value: `error`
2. Register the commnand in the `commandRegistry` in repl.go
3. Add the command to the help string in command_help.go
