package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, arg ...string) error {
	if len(arg) < 1 {
		return errors.New("Must specify a pokemon")
	}

	pokemonName := arg[0]
	pokemon, ok := cfg.caughtPokemon[pokemonName] 
	if !ok {
		return errors.New("you have not caught that pokemon")
	}

	fmt.Printf("Name: %v\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, v := range pokemon.Stats {
		fmt.Printf("  -%v: %v\n", v.Stat.Name, v.BaseStat)
	}
	fmt.Println("Types:")
	for _, types := range pokemon.Types {
		fmt.Printf("  - %v\n", types.Type.Name)
	}
	return nil
}
