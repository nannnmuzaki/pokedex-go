package main

import "fmt"

func inspect(c *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("inspect command need argument <pokemon-name>")
	}

	if len(args) > 1 {
		return fmt.Errorf("inspect command only accept one argument <pokemon-name>")
	}

	pokemonName := args[0]
	fmt.Printf("inspect %s\n", pokemonName)
	value, exist := c.caughtPokemon[pokemonName]
	if !exist {
		fmt.Printf("you have not caught that pokemon\n")
		return nil
	}
	fmt.Printf("Name: %s\n", value.Name)
	fmt.Printf("Height: %d\n", value.Height)
	fmt.Printf("Weight: %d\n", value.Weight)
	fmt.Printf("Stats:\n")
	for _, element := range value.Stats {
		fmt.Printf("   -%s: %d\n", element.Stat.Name, element.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, element := range value.Types {
		fmt.Printf("   -%s\n", element.Type.Name)
	}

	return nil
}
