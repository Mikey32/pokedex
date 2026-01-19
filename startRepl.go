package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/Mikey32/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *pokedexConfig, args ...string) error
}

type pokedexConfig struct {
	pokedClient *pokeapi.Client
	next        string
	previous    string
	name        string
	pokemons    map[string]pokeapi.Pokemon
}

func startRepl(cfg *pokedexConfig) {

	mapCommands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    help,
		},
		"map": {
			name:        "map",
			description: "Shows next 20 locations",
			callback:    showMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Shows previous 20 locations",
			callback:    showMapb,
		},
		"explore": {
			name:        "explore",
			description: "Look for pokeman's in a specific area of the map",
			callback:    explore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a pokemon.",
			callback:    catch,
		},
		"inspect": {
			name:        "inspect",
			description: "inspect pokemon",
			callback:    inspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Shows all the captured pokemons.",
			callback:    pokedex,
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	for i := 0; ; i-- {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		cleaned := cleanInput(text)
		if len(cleaned) == 0 {
			continue
		}
		cmd, ok := mapCommands[cleaned[0]]
		if !ok {
			fmt.Println("Unknown command")
		} else {
			args := cleaned[1:]
			err := cmd.callback(cfg, args...)
			if err != nil {
				fmt.Println(err)
			}
		}
		//fmt.Printf("Your command was: %s \n", cleaned[0])

	}
}
