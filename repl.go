package main

import (
	"strings"
	"bufio"
	"fmt"
	"os"
)

func commandHelp() error {
	cliCommands := getCommands()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage: ")

	for _, commandValue := range cliCommands {
		fmt.Printf("%s : %s\n", commandValue.name, commandValue.description)
	}

	return nil
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func getCommands() map[string]cliCommand {
	var cliCommands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name: "help",
			description: "Displays a help message",
			callback: commandHelp,
		},
	}
	return cliCommands
}

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func cleanInput(text string) []string {
	res := strings.Fields(strings.ToLower(text))
	return res
}

func startRepl(){
	scanner := bufio.NewScanner(os.Stdin)

	cliCommands := getCommands()
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		input := cleanInput(scanner.Text())
		if len(input) == 0 {
			continue
		}

		commandName := input[0]
		command, ok := cliCommands[commandName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback()
		if err != nil {
			fmt.Println("Command callback failed")
		}

	}
}
