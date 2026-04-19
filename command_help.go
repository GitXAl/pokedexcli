package main

import "fmt"

func commandHelp(config *configStruct) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	for _, command := range supportedCommands {
		fmt.Println(command.str())
	}
	return nil
}
