package generator

import (
	"fmt"
	"os"
	"path/filepath"

	"crud-generator/constants"
	"crud-generator/generator/model"
)

var projectFolders = []string{
	"api",
	"config",
	"constants",
	"helper",
	"sql",
}

func GenerateProject(cfg model.ProjectConfig) error {
	if err := createFolders(cfg); err != nil {
		return err
	}
	if err := createFiles(cfg); err != nil {
		return err
	}

	return nil
}

func createFolders(cfg model.ProjectConfig) error {
	if err := os.MkdirAll(cfg.Name, constants.FolderPermission); err != nil {
		return fmt.Errorf("failed to create main folder %s: %w", cfg.Name, err)
	}

	for _, sub := range projectFolders {
		folderPath := filepath.Join(cfg.Name, sub)
		if err := os.MkdirAll(folderPath, constants.FolderPermission); err != nil {
			return fmt.Errorf("failed to create sub folders %s: %w", folderPath, err)
		}
	}

	return nil
}

func createFiles(cfg model.ProjectConfig) error {
	return nil
}
