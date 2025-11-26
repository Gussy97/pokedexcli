package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Gussy97/pokedexcli/internal/pokeapi"
)

type config struct {
	pokeapiCLient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	pokedex          map[string]pokeapi.Pokemon
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}
		command := words[0]

		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		cliCommand, ok := getCommands()[command]

		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := cliCommand.callback(cfg, args...)
		if err != nil {
			fmt.Println(err)
		}
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Attempts to catch a pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "Inspects a pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Prints your pokedex",
			callback:    commandPokedex,
		},
		"explore": {
			name:        "explore <area_name>",
			description: "Prints out a list of pokemon found at <area_name>",
			callback:    commandExplore,
		},
		"map": {
			name:        "map",
			description: "Prints out the next 20 location names",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Prints out the previous 20 location names",
			callback:    commandMapb,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
}
