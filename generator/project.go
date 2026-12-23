package generator

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ex-enryuu/gopg/constants"
	"github.com/ex-enryuu/gopg/model"
)

func GenerateProject(cfg model.ProjectConfig) error {
	_, err := os.Stat(cfg.Name)
	if err == nil {
		return fmt.Errorf("folder %s already exists", cfg.Name)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to check folder %s: %w", cfg.Name, err)
	}
	cfg.EnvGroups = buildEnvGroups(cfg)

	if err := copyTemplateFolder("project", cfg.Name, cfg); err != nil {
		return err
	}

	if cfg.Database != "" {
		if err := copyTemplateFolder("database", cfg.Name, cfg); err != nil {
			return err
		}
	}

	if err := copyEnvFile(cfg); err != nil {
		return err
	}
	return nil
}

func copyEnvFile(cfg model.ProjectConfig) error {
	envExamplePath := filepath.Join(cfg.Name, ".env.example")
	envPath := filepath.Join(cfg.Name, ".env")

	content, err := os.ReadFile(envExamplePath)
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", envExamplePath, err)
	}

	if err := os.WriteFile(envPath, content, constants.FilePermission); err != nil {
		return fmt.Errorf("failed to create %s: %w", envPath, err)
	}
	return nil
}
