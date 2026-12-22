package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	return strings.Fields(output)
}

func startRepl() {

	for {
		scanner := bufio.NewScanner(os.Stdin)
		fmt.Printf("Pokedex > ")

		if !scanner.Scan() {
			break
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		cleanedInput := words[0]
		fmt.Printf("Your command was: %s\n", cleanedInput)

		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "reading standard input:", err)
		}
	}
}
