package cmd

import (
	"errors"
	"fmt"
)

func Run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return errors.New("command is required")
	}

	command := args[0]
	commandArgs := args[1:]

	switch command {
	case "init":
		return runInit(commandArgs)
	case "add":
		return runAdd(commandArgs)
	default:
		printUsage()
		return fmt.Errorf("unknown command %s", command)
	}
}

func printUsage() {
	fmt.Println("usage:")
}
