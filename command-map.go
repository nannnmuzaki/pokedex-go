package main

import "fmt"

func mapCommand(cfg *config) error {
	locationsRes, err := cfg.pokeapiClient.ListLocations(cfg.mapNextUrl)

	if err != nil {
		return err
	}

	cfg.mapNextUrl = locationsRes.Next
	cfg.mapPrevUrl = locationsRes.Previous

	for _, loc := range locationsRes.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func mapbCommand(cfg *config) error {
	locationsRes, err := cfg.pokeapiClient.ListLocations(cfg.mapPrevUrl)

	if err != nil {
		return err
	}

	cfg.mapNextUrl = locationsRes.Next
	cfg.mapPrevUrl = locationsRes.Previous

	for _, loc := range locationsRes.Results {
		fmt.Println(loc.Name)
	}

	return nil
}
