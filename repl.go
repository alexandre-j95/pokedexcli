package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/alexandre-j95/pokedexcli/pokeapi"
)

type config struct {
	commands         map[string]cliCommand
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	caughtPokemon map[string]pokeapi.Pokemon
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println()
		fmt.Print("Pokedex > ")
		scanner.Scan()

		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		commandName := input[0]
		args := []string{}
		if len(input) > 1 {
			args = input[1:]
		}

		cmd, ok := cfg.commands[commandName]
		if !ok {
			fmt.Println()
			fmt.Println("Unknown command")
			continue
		}

		err := cmd.callback(cfg, args...)
		if err != nil {
			fmt.Printf("%s", err)
		}

	}
}

func cleanInput(text string) []string {
	res := strings.Fields(strings.ToLower(text))
	return res
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the names of the next 20 locations in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of the previous 20 locations in the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name: "explore location",
			description: "Lists all the pokemon in the specified area",
			callback: commandExplore,
		},
		"catch":{
			name: "catch pokemon",
			description: "Tries to catch the specified pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name: "inspect pokemon",
			description: "Prints the stats of the specified pokemon, if it has been caught",
			callback: commandInspect,
		},
		"pokedex": {
			name: "pokedex",
			description: "Prints every caught pokemon",
			callback: commandPokedex,
		},
	}
}
