package cmd

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/ex-enryuu/gopg/constants"
	gene "github.com/ex-enryuu/gopg/generator"
	modl "github.com/ex-enryuu/gopg/model"
)

var (
	// error message
	errProjectNameRequired = errors.New("project name is required, example: gopg init be-example")

	// whitelist database,
	supportDatabase = []string{
		constants.DatabasePostgres,
	}
)

func runInit(args []string) error {
	// Check name in command line after init
	if len(args) == 0 {
		return errProjectNameRequired
	}
	name := strings.TrimSpace(args[0])
	if name == "" {
		return errProjectNameRequired
	}

	// read option in command
	options, err := parseOptions(args[1:])
	if err != nil {
		return err
	}

	database := options["db"]
	if database != "" && !slices.Contains(supportDatabase, database) {
		return fmt.Errorf("unsupported database %s, available: %s", database, strings.Join(supportDatabase, ","))
	}

	cfg := modl.ProjectConfig{
		Name:      name,
		GoVersion: strings.TrimPrefix(runtime.Version(), "go"),
		Database:  database,
	}

	if err := gene.GenerateProject(cfg); err != nil {
		return err
	}

	if err := gene.TidyProject(cfg.Name); err != nil {
		fmt.Printf("warning: %v\n", err)
		fmt.Printf("run 'go mod tidy' manually inside %s\n", cfg.Name)
	}

	fmt.Printf("project %s successfully created\n", cfg.Name)
	return nil
}
