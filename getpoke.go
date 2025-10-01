package main

// function for get request to API for pokemon
// check errors, store returned data in cache, parse JSON into structs and return data, error to command "explore"
import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	c "pokedex/internal/pokecache"
	p "pokedex/pokeapi"
)

func getPoke(url string, pc *c.Cache) (p.LocationArea, error) {
	var jLoc []byte
	_, ok := pc.Mem[url]
	if !ok {
		// get Location Area Page response using url
		res, e := http.Get(url)
		if e != nil {
			return p.LocationArea{}, e
		}
		defer res.Body.Close()
		// Check response status for OK http response code
		if res.StatusCode != http.StatusOK {
			return p.LocationArea{}, fmt.Errorf("non-OK HTTP status: %s", res.Status)
		}

		// read res.Body into io reader
		jLoc, e = io.ReadAll(res.Body)
		if e != nil {
			return p.LocationArea{}, e
		}
		pc.Add(url, jLoc)
	} else {
		jLoc = pc.Mem[url].Val
	}
	// unmarshall JSON location data into encounter struct
	var pokemon p.LocationArea
	e := json.Unmarshal(jLoc, &pokemon)
	if e != nil {
		return p.LocationArea{}, e
	}

	return pokemon, nil
}
