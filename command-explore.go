package main

import "fmt"

func explore(cfg *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("explore command need argument <area-name>")
	}

	if len(args) > 1 {
		return fmt.Errorf("explore command only accept one argument <area-name>")
	}

	areaName := args[0]
	fmt.Println("Args: ")
	for i, arg := range args {
		fmt.Printf("arg[%d]: %s\n", i, arg)
	}
	locationRes, err := cfg.pokeapiClient.GetLocation(areaName)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %v...\n", locationRes.Name)
	fmt.Printf("Found Pokemon: \n")
	for _, pokemon := range locationRes.PokemonEncounters {
		fmt.Printf("- %v\n", pokemon.Pokemon.Name)
	}
	return nil
}
