package main

import "fmt"

func helpCommand(cfg *config, args ...string) error {
	if len(args) > 0 {
		return fmt.Errorf("help command doesn't accept argument")
	}

	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for key, cmd := range cfg.cliCommands {
		fmt.Printf("%s: %s\n", key, cmd.description)
	}
	return nil
}
