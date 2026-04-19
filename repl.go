package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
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
	}
}

// supported_commands["help"].callback = commandHelp

func startRepl() {
	new_scanner := bufio.NewScanner(os.Stdin)
	var command_input string
	var command_slice []string
	for {
		fmt.Print("Pokedex > ")
		new_scanner.Scan()
		command_input = new_scanner.Text()
		command_slice = cleanInput(command_input)
		if len(command_slice) == 0 {
			continue
		}
		if command_struct, exists := supportedCommands[command_slice[0]]; exists {
			if err := command_struct.callback(); err != nil {
				fmt.Printf("Error: %v", err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	for _, command := range supportedCommands {
		fmt.Println(command.str())
	}
	return nil
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}
