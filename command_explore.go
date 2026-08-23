package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, arg ...string) error {
	if len(arg) < 1 {
		return errors.New("No location provided")
	}

	name := arg[0]
	location, err := cfg.pokeapiClient.GetLocation(name)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s", location.Name)
	fmt.Println("Found pokemon:")
	for _, pokemon := range location.PokemonEncounters {
		fmt.Printf("- %s\n", pokemon.Pokemon.Name)
	}
	return nil
}
