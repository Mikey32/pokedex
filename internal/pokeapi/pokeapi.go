package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Mikey32/pokedexcli/internal/pokecache"
)

type nav struct {
	Next     string   `json:"next"`
	Previous string   `json:"previous"`
	Results  []result `json:"results"`
}

type result struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type pokeLoc struct {
	Name              string             `json:"name"`
	PokemonEncounters []pokemonEncounter `json:"pokemon_encounters"`
}

type pokemonEncounter struct {
	Pokemon pokemonRef `json:"pokemon"`
}

type pokemonRef struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Pokemon struct {
	Name            string `json:"name"`
	Base_Experience int    `json:"base_experience"`
	Height          int    `json:"height"`
	Weight          int    `json:"weight"`
}

type Client struct {
	cache *pokecache.Cache
}

const (
	baseURL = "https://pokeapi.co/api/v2"
)

func NewClient(cache *pokecache.Cache) *Client {
	return &Client{
		cache: cache,
	}
}

func (c *Client) DisplayMapInfo(pageURL *string, args []string) (nav, error) {
	url := baseURL + "/location-area/"
	if pageURL != nil && *pageURL != "" {
		url = *pageURL
	}
	// Check Cache
	if data, ok := c.cache.Get(url); ok {
		var out nav
		if err := json.Unmarshal(data, &out); err != nil {
			return nav{}, err
		}
		return out, nil
	}
	//fall back to HTTP
	res, err := http.Get(url)
	if err != nil {
		return nav{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nav{}, err
	}
	// store in cache
	c.cache.Add(url, body)

	var out nav
	if err := json.Unmarshal(body, &out); err != nil {
		return nav{}, err
	}
	return out, nil
}

func (c *Client) Explore(area string) (pokeLoc, error) {
	url := baseURL + "/location-area/" + area + "/"
	fmt.Println("Area:", area, "URL", url)
	//Check Cache
	if data, ok := c.cache.Get(url); ok {
		var out pokeLoc
		if err := json.Unmarshal(data, &out); err != nil {
			return pokeLoc{}, nil
		}
	}
	//fall back to HTTP
	res, err := http.Get(url)
	if err != nil {
		return pokeLoc{}, nil
	}
	defer res.Body.Close()
	body, err := io.ReadAll((res.Body))
	if err != nil {
		return pokeLoc{}, nil
	}
	// store in cache
	c.cache.Add(url, body)

	var out pokeLoc
	if err := json.Unmarshal(body, &out); err != nil {
		return pokeLoc{}, nil
	}
	return out, nil
}

func (c *Client) Capture(pokemon_name string) (Pokemon, error) {
	url := baseURL + "/pokemon/" + pokemon_name + "/"
	fmt.Println("Area:", pokemon_name, "URL", url)
	//Check Cache
	if data, ok := c.cache.Get(url); ok {
		var out pokeLoc
		if err := json.Unmarshal(data, &out); err != nil {
			return Pokemon{}, nil
		}
	}
	//fall back to HTTP
	res, err := http.Get(url)
	if err != nil {
		return Pokemon{}, nil
	}
	defer res.Body.Close()
	body, err := io.ReadAll((res.Body))
	if err != nil {
		return Pokemon{}, nil
	}
	// store in cache
	c.cache.Add(url, body)

	var out Pokemon
	if err := json.Unmarshal(body, &out); err != nil {
		return Pokemon{}, nil
	}
	return out, nil
}
