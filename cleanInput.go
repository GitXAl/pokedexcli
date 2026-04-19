package main

import (
	"strings"
)

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	cleaned_input := []string{}
	for _, element := range strings.Split(text, " ") {
		if element != "" {
			cleaned_input = append(cleaned_input, element)
		}
	}
	return cleaned_input
}
