package main

import (
	"fmt"
)

func commandHelp(cfg *config, args ...string) error {
	cliCommands := getCommands()
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage: ")
	fmt.Println()

	for _, commandValue := range cliCommands {
		fmt.Printf("%s : %s\n", commandValue.name, commandValue.description)
	}

	return nil
}
