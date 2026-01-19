package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	var words []string
	noWsText := strings.ToLower(strings.TrimSpace(text))
	words = strings.Fields(noWsText)
	return words
}

func commandExit(cfg *pokedexConfig, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func help(cfg *pokedexConfig, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for name, cmd := range mapCommands {
		fmt.Printf("%s: %s\n", name, cmd.description)
	}
	return nil
}

func showMap(cfg *pokedexConfig, args ...string) error {
	data, err := cfg.pokedClient.DisplayMapInfo(&cfg.next, args)
	if err != nil {
		return err
	}
	//
	cfg.next = data.Next
	cfg.previous = data.Previous

	for _, result := range data.Results {
		fmt.Println(result.Name)
	}
	return nil
}

func showMapb(cfg *pokedexConfig, args ...string) error {
	data, err := cfg.pokedClient.DisplayMapInfo(&cfg.previous, args)
	if err != nil {
		return err
	}
	//
	cfg.next = data.Next
	cfg.previous = data.Previous

	for _, result := range data.Results {
		fmt.Println(result.Name)
	}
	return nil
}

func explore(cfg *pokedexConfig, args ...string) error {

	if len(args) < 1 {
		fmt.Println("You must choose an area to explore.")
		return nil
	}
	data, err := cfg.pokedClient.Explore(args[0])
	if err != nil {
		return err
	}
	cfg.name = data.Name
	fmt.Println("Exploring " + cfg.name + "...")
	if len(data.PokemonEncounters) > 0 {
		fmt.Println("Found Pokemon:")
	} else {
		fmt.Println("No Pokemon found.")
		return nil
	}
	for _, pokemon := range data.PokemonEncounters {
		fmt.Println(" - " + pokemon.Pokemon.Name)
	}

	return nil
}

func catch(cfg *pokedexConfig, args ...string) error {
	if len(args) < 1 {
		fmt.Println("You must choose an pokeman to capture.")
		return nil
	}
	pokemon := args[0]
	data, err := cfg.pokedClient.Capture(pokemon)
	if err != nil {
		return err
	}
	cfg.name = data.Name
	fmt.Println("Throwing a Pokeball at " + pokemon + "...")
	Xp := data.Base_Experience
	attempt := rand.Intn(200)
	if attempt > Xp {
		fmt.Println(pokemon + " was caught!")
		cfg.pokemons[pokemon] = data
	} else {
		fmt.Println(pokemon + " escaped!")
	}

	return nil
}

func inspect(cfg *pokedexConfig, args ...string) error {
	pokemon := args[0]
	value, exists := cfg.pokemons[pokemon]
	if exists {
		fmt.Println(" Name:", value.Name, "\n Base Experience", value.Base_Experience, "\n Height:", value.Height)
		return nil
	} else {
		fmt.Println("You don't seem to have ", value)
		return nil
	}
}

func pokedex(cfg *pokedexConfig, args ...string) error {
	for _, value := range cfg.pokemons {
		fmt.Println(" - " + value.Name)
	}
	return nil
}
