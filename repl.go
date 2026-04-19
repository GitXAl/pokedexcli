package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type configStruct struct {
	next     string
	previous string
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *configStruct) error
}

func (c *cliCommand) str() string {
	return fmt.Sprintf("%s: %s", c.name, c.description)
}

var supportedCommands map[string]cliCommand

func init() {
	supportedCommands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the names of the next 20 location areas in the Pokemon World",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the names of the previous 20 location areas in the Pokemon World",
			callback:    commandMapb,
		},
	}
}

// supported_commands["help"].callback = commandHelp

func startRepl() {
	new_scanner := bufio.NewScanner(os.Stdin)
	var command_input string
	var command_slice []string
	configs := &configStruct{
		next:     PA_LOCATION_AREA_URL,
		previous: "",
	}
	for {
		fmt.Print("Pokedex > ")
		new_scanner.Scan()
		command_input = new_scanner.Text()
		command_slice = cleanInput(command_input)
		if len(command_slice) == 0 {
			continue
		}
		if command_struct, exists := supportedCommands[command_slice[0]]; exists {
			if err := command_struct.callback(configs); err != nil {
				fmt.Printf("Error: %v\n", err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}
