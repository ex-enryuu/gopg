package main

import (
	"fmt"
	"os"

	"github.com/ex-enryuu/gopg/cmd"
)

func main() {
	var err error

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "init":
		err = cmd.RunInit(os.Args[2:])
	default:
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("usage:")
	fmt.Println("crudgen init <project-name> create new project skeleton")
}
