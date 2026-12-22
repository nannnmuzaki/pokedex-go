package main

func main() {
	cfg := &config{
		cliCommands: map[string]cliCommand{
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    helpCommand,
			},
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
		},
	}

	startRepl(cfg)
}
