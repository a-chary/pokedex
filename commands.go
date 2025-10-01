package main

import (
	"fmt"
	"math/rand"
	"os"
	"time"

	c "pokedex/internal/pokecache"
	p "pokedex/pokeapi"
)

var Comms map[string]cliCommand
var aCache *c.Cache
var pokedex = make(map[string]p.Pokemon)

type Config struct {
	NextPage string
	PrevPage string
}

func init() {
	Comms = map[string]cliCommand{
		"exit": {
			name:     "exit",
			desc:     "Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name:     "help",
			desc:     "Displays a help message",
			callback: commandHelp,
		},
		"map": {
			name:     "map",
			desc:     "Show next 20 map area locations",
			callback: commandMap,
		},
		"mapb": {
			name:     "mapb",
			desc:     "Show previous 20 map area locations",
			callback: commandMapb,
		},
		"explore": {
			name:     "explore <location>",
			desc:     "Show Pokemon in a named area location",
			callback: commandExplore,
		},
		"catch": {
			name:     "catch <pokemon_name>",
			desc:     "Random chance to catch named pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name:     "inspect <pokemon_name>",
			desc:     "View stats of (caught) Pokemon in Pokedex",
			callback: commandInspect,
		},
		"pokedex": {
			name:     "pokedex",
			desc:     "View list of Pokemon in Pokedex",
			callback: commandPokedex,
		},
	}
	aCache = c.NewCache(5 * time.Second)
}

type cliCommand struct {
	name     string
	desc     string
	callback func(*Config, string) error
}

func commandExit(cfg *Config, param string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *Config, param string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage: ")
	fmt.Println()
	for _, comm := range Comms {
		fmt.Printf("%s: %s\n", comm.name, comm.desc)
	}
	return nil
}

func commandMap(cfg *Config, param string) error {
	var reqUrl string
	if cfg.NextPage == "" {
		reqUrl = p.ApiUrl + p.LocAreaPath
	} else {
		reqUrl = cfg.NextPage
	}
	loc, e := getLocation(reqUrl, aCache)
	if e != nil {
		return e
	}
	cfg.NextPage = loc.Next
	cfg.PrevPage = loc.Previous
	for _, location := range loc.Results {
		fmt.Printf("%s\n", location.Name)
	}
	return nil

}

func commandMapb(cfg *Config, param string) error {
	if cfg.PrevPage == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	loc, e := getLocation(cfg.PrevPage, aCache)
	if e != nil {
		return e
	}
	cfg.NextPage = loc.Next
	cfg.PrevPage = loc.Previous
	for _, location := range loc.Results {
		fmt.Printf("%s\n", location.Name)
	}
	return nil
}

// explore command -- calls a 'get pokemon list' type function with location and cache
// checks function call for errors, prints list of pokemon to terminal
func commandExplore(cfg *Config, param string) error {
	if param == "" {
		return fmt.Errorf("usage: explore <location> - no location provided")
	}
	reqUrl := p.ApiUrl + p.LocAreaPath + param + "/"
	// locs is a LocationArea struct that countains PokemonEncounters, which is a slice of NamedResponse items
	locs, e := getPoke(reqUrl, aCache)
	if e != nil {
		return e
	}
	for _, encounter := range locs.PokemonEncounters {
		fmt.Printf("%s\n", encounter.Pokemon.Name)
	}
	return nil
}

func commandCatch(cfg *Config, param string) error {
	if param == "" {
		return fmt.Errorf("usage: catch <pokemon_name> - no name provided")
	}
	reqUrl := p.ApiUrl + p.PokePath + param + "/"
	// get pokemon returns a Pokemon struct, which contains way too many stats about a pokemon species
	poke, e := getPokemon(reqUrl, aCache)
	if e != nil {
		return e
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", param)
	chanceToCatch := 0.9 - float64(poke.BaseExperience)/1000.0
	roll := rand.Float64()
	if roll <= chanceToCatch {
		pokedex[poke.Species.Name] = poke
		fmt.Printf("%s was caught!\n", param)
	} else {
		fmt.Printf("%s escaped!\n", param)
	}

	return nil
}

func commandInspect(cfg *Config, param string) error {
	if param == "" {
		return fmt.Errorf("usage: inspect <pokemon_name> - no name provided")
	}
	poke, ok := pokedex[param]
	if !ok {
		return fmt.Errorf("no %s in pokedex - cannot inspect", param)
	}
	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\nStats:\n", poke.Species.Name, poke.Height, poke.Weight)
	for _, stat := range poke.Stats {
		fmt.Printf(" -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, kind := range poke.Types {
		fmt.Printf(" -%s\n", kind.Type.Name)
	}

	return nil
}

func commandPokedex(cfg *Config, param string) error {
	if len(pokedex) == 0 {
		return fmt.Errorf("no Pokemon in Pokedex")
	}
	fmt.Println("Your Pokedex:")
	for _, poke := range pokedex {
		fmt.Printf("%s\n", poke.Species.Name)
	}
	return nil
}
