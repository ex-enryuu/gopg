package cmd

import (
	"errors"
	"fmt"
	"runtime"
	"strings"

	cons "github.com/ex-enryuu/gopg/constants"
	gene "github.com/ex-enryuu/gopg/generator"
	modl "github.com/ex-enryuu/gopg/model"
)

var errProjectNameRequired = errors.New(cons.MsgProjectNameRequired)

func RunInit(args []string) error {
	// Check name in command line after init
	if len(args) == 0 {
		return errProjectNameRequired
	}
	name := strings.TrimSpace(args[0])
	if name == "" {
		return errProjectNameRequired
	}

	cfg := modl.ProjectConfig{
		Name:      name,
		GoVersion: strings.TrimPrefix(runtime.Version(), "go"),
	}

	if err := gene.GenerateProject(cfg); err != nil {
		return err
	}

	fmt.Printf("project %s successfully created", cfg.Name)
	return nil
}
