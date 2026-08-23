package main

import (
	"time"

	"github.com/alexandre-j95/pokedexcli/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second, time.Minute * 5)
	cfg := &config{
		getCommands(),
		pokeClient,
		nil,
		nil,
		map[string]pokeapi.Pokemon{},
	}
	startRepl(cfg)
}
