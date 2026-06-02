package main

import (
	"fmt"
	"os"

	"impulse/simple/internal/config"
	"impulse/simple/internal/event"
	"impulse/simple/internal/game"
)

func main() {
	configPath := "testdata/configs/default.json"
	eventsPath := "testdata/scenarios/default.events"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}
	if len(os.Args) > 2 {
		eventsPath = os.Args[2]
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		fatal(err)
	}

	events, err := event.Load(eventsPath)
	if err != nil {
		fatal(err)
	}

	out, err := game.Run(cfg, events)
	if err != nil {
		fatal(err)
	}

	fmt.Println(out)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
