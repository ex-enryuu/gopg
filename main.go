package main

import (
	"fmt"
	"os"

	"github.com/ex-enryuu/gopg/cmd"
)

func main() {
	if err := cmd.Run(os.Args[1:]); err != nil {
		fmt.Println("error: ", err)
		os.Exit(1)
	}
}
