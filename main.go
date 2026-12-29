package main

import (
	"time"

	"github.com/nannnmuzaki/pokedex-go/internal/pokeapi"
)

func main() {
	timeout := 30 * time.Second
	cacheInterval := 30 * time.Second
	pokeClient := pokeapi.NewClient(timeout, cacheInterval)
	cfg := &config{
		cliCommands: map[string]cliCommand{
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    helpCommand,
			},
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"map": {
				name:        "map",
				description: "Displays the names of 20 location areas in the Pokemon world. Each subsequent call to map should display the next 20 locations",
				callback:    mapCommand,
			},
			"mapb": {
				name:        "mapb",
				description: "Displays the names previous of 20 location areas in the Pokemon world. Each subsequent call to map should display the previous 20 locations",
				callback:    mapbCommand,
			},
			"explore": {
				name:        "explore",
				description: "Displays the names of all Pokémon found in that area.",
				callback:    explore,
			},
		},
		pokeapiClient: pokeClient,
		mapNextUrl:    nil,
		mapPrevUrl:    nil,
	}

	startRepl(cfg)
}
