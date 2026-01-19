package main

import (
	"time"

	"github.com/Mikey32/pokedexcli/internal/pokeapi"
	"github.com/Mikey32/pokedexcli/internal/pokecache"
)

var mapCommands map[string]cliCommand

func main() {
	cache := pokecache.NewCache(5 * time.Second)
	pokeClient := pokeapi.NewClient(cache)
	cfg := &pokedexConfig{
		pokedClient: pokeClient,
		pokemons:    make(map[string]pokeapi.Pokemon),
	}
	startRepl(cfg)
}
