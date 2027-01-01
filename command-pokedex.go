package main

import "fmt"

func pokedex(c *config, args ...string) error {
	if len(args) > 0 {
		return fmt.Errorf("pokedex command doesn't accept argument")
	}

	if len(c.caughtPokemon) == 0 {
		fmt.Printf("Your Pokedex: \n")
		fmt.Printf("   -\n")
		fmt.Printf("You haven't caught any Pokemon, try catching them with catch command!")
		return nil
	}

	fmt.Printf("Your Pokedex: \n")
	for _, element := range c.caughtPokemon {
		fmt.Printf("   - %s\n", element.Name)
	}

	return nil
}
