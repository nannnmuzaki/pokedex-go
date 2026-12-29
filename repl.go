package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/nannnmuzaki/pokedex-go/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	cliCommands   map[string]cliCommand
	pokeapiClient pokeapi.Client
	mapNextUrl    *string
	mapPrevUrl    *string
	caughtPokemon map[string]pokeapi.ResPokemon
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	return strings.Fields(output)
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	cliCommands := cfg.cliCommands

	for {
		fmt.Printf("Pokedex > ")

		if !scanner.Scan() {
			break
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		cleanedCommand := words[0]
		cleanedArgs := words[1:]
		command, ok := cliCommands[cleanedCommand]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.callback(cfg, cleanedArgs...); err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "reading standard input:", err)
	}
}
