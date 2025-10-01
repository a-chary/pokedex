package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	wordList := strings.Fields(text)
	var cleanWordList []string
	for _, w := range wordList {
		cleanWordList = append(cleanWordList, strings.ToLower(w))
	}
	return cleanWordList
}

func main() {

	scan := bufio.NewScanner(os.Stdin)
	var cfg Config
	cfgPtr := &cfg
	for {
		fmt.Print("Pokedex > ")
		scan.Scan()
		words := scan.Text()
		if len(words) == 0 {
			continue
		}
		// modify to take two-word arguments, command call with cWords[1]
		cWords := cleanInput(words)
		command, ok := Comms[cWords[0]]
		if ok {
			if len(cWords) < 2 {
				cWords = append(cWords, "")
			}
			e := command.callback(cfgPtr, cWords[1])
			if e != nil {
				fmt.Printf("Error: %v\n", e)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
