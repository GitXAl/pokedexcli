package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func commandMapb(config *configStruct) error {
	if config.previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	response, err := http.Get(config.previous)
	if err != nil {
		return err
	}
	var data locationResponse
	decoder := json.NewDecoder(response.Body)
	if err := decoder.Decode(&data); err != nil {
		return err
	}
	config.previous = data.Previous
	config.next = data.Next
	for _, area := range data.Results {
		fmt.Println(area.Name)
	}
	return nil
}
