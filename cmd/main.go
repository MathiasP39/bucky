package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"ingfiak/bucky/internal"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "erreur :", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := internal.LoadConfig()
	if err != nil {
		return err
	}

	client, err := internal.NewClient(cfg)
	if err != nil {
		return err
	}

	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = tea.NewProgram(internal.NewApp(client)).Run()
	return err
}
