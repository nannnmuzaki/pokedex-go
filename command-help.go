package main

import "fmt"

func helpCommand(cfg *config) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for key, cmd := range cfg.cliCommands {
		fmt.Printf("%s: %s\n", key, cmd.description)
	}
	return nil
}
