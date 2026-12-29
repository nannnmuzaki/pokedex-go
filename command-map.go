package main

import "fmt"

func mapCommand(cfg *config, args ...string) error {
	if len(args) > 0 {
		return fmt.Errorf("map command doesn't accept argument")
	}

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

func mapbCommand(cfg *config, args ...string) error {
	if len(args) > 0 {
		return fmt.Errorf("mapb command doesn't accept argument")
	}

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
