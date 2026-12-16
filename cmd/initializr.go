package cmd

import (
	"errors"
	"fmt"
	"runtime"
	"strings"

	"crud-generator/constants"
	"crud-generator/generator"
	"crud-generator/generator/model"
)

var errProjectNameRequired = errors.New(constants.MsgProjectNameRequired)

func RunInit(args []string) error {
	// Check name in command line after init
	if len(args) == 0 {
		return errProjectNameRequired
	}
	name := strings.TrimSpace(args[0])
	if name == "" {
		return errProjectNameRequired
	}

	cfg := model.ProjectConfig{
		Name:      name,
		GoVersion: strings.TrimPrefix(runtime.Version(), "go"),
	}

	if err := generator.GenerateProject(cfg); err != nil {
		return err
	}

	fmt.Printf("project %s successfully created", cfg.Name)
	return nil
}
