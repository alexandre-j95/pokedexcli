package main

import (
	"time"

	"github.com/alexandre-j95/pokedexcli/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		getCommands(),
		pokeClient,
		nil,
		nil,
	}
	startRepl(cfg)
}
