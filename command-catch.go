package main

import (
	"fmt"
	"math/rand"
)

func catch(c *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("catch command need argument <pokemon-name>")
	}

	if len(args) > 1 {
		return fmt.Errorf("catch command only accept one argument <pokemon-name>")
	}

	name := args[0]

	val, exist := c.caughtPokemon[name]

	if exist {
		fmt.Printf("You already caught %s\n", val.Name)
		return nil
	}

	pokemonRes, err := c.pokeapiClient.GetPokemon(name)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonRes.Name)

	catchChance := 1.0 / (1.0 + float64(pokemonRes.BaseExperience)/100.0)
	if rand.Float64() < catchChance {
		fmt.Printf("%s was caught!\n", pokemonRes.Name)
		c.caughtPokemon[pokemonRes.Name] = pokemonRes
	} else {
		fmt.Printf("%s escaped!\n", pokemonRes.Name)
	}

	return nil
}
