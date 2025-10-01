package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	c "pokedex/internal/pokecache"
	p "pokedex/pokeapi"
)

func getPokemon(url string, pc *c.Cache) (p.Pokemon, error) {
	var jPok []byte
	_, ok := pc.Mem[url]
	if !ok {
		// get Pokemon response from GET request
		res, e := http.Get(url)
		if e != nil {
			return p.Pokemon{}, e
		}
		defer res.Body.Close()
		// Check response status for OK http response code
		if res.StatusCode != http.StatusOK {
			return p.Pokemon{}, fmt.Errorf("non-OK HTTP status: %s", res.Status)
		}

		// read res.Body into io reader
		jPok, e = io.ReadAll(res.Body)
		if e != nil {
			return p.Pokemon{}, e
		}
		// cache result
		pc.Add(url, jPok)
	} else {
		jPok = pc.Mem[url].Val
	}
	// unmarshall JSON location data into location struct
	var poke p.Pokemon
	e := json.Unmarshal(jPok, &poke)
	if e != nil {
		return p.Pokemon{}, e
	}

	return poke, nil
}
