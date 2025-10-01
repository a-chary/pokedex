package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	c "pokedex/internal/pokecache"
	p "pokedex/pokeapi"
)

func getLocation(url string, pc *c.Cache) (p.LocationAreaPage, error) {
	var jLoc []byte
	_, ok := pc.Mem[url]
	if !ok {
		// get Location Area Page response slice of bytes using getBytes
		res, e := http.Get(url)
		if e != nil {
			return p.LocationAreaPage{}, e
		}
		defer res.Body.Close()
		// Check response status for OK http response code
		if res.StatusCode != http.StatusOK {
			return p.LocationAreaPage{}, fmt.Errorf("non-OK HTTP status: %s", res.Status)
		}

		// read res.Body into io reader
		jLoc, e = io.ReadAll(res.Body)
		if e != nil {
			return p.LocationAreaPage{}, e
		}
		pc.Add(url, jLoc)
	} else {
		jLoc = pc.Mem[url].Val
	}
	// unmarshall JSON location data into location struct
	var loc p.LocationAreaPage
	e := json.Unmarshal(jLoc, &loc)
	if e != nil {
		return p.LocationAreaPage{}, e
	}

	return loc, nil
}
