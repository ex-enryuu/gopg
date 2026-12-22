package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ex-enryuu/gopg/generator"
	"github.com/ex-enryuu/gopg/model"
)

var errModuleNameRequired = errors.New("module name is required, example: gopg add user")

func runAdd(args []string) error {
	if len(args) == 0 {
		return errModuleNameRequired
	}
	name := strings.TrimSpace(args[0])
	if name == "" {
		return errModuleNameRequired
	}

	cfg := model.ModuleConfig{
		Name: name,
	}

	if err := generator.GenerateModule(cfg); err != nil {
		return err
	}

	fmt.Printf("module %s successfully created", cfg.Name)
	return nil
}
