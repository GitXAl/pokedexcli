package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	new_scanner := bufio.NewScanner(os.Stdin)
	var command_input string
	// var temp []string
	for {
		fmt.Print("Pokedex > ")
		new_scanner.Scan()
		command_input = new_scanner.Text()
		fmt.Printf("Your command was: %v\n", cleanInput(command_input)[0])
	}
}
