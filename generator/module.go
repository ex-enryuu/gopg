package generator

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ex-enryuu/gopg/model"
)

func GenerateModule(cfg model.ModuleConfig) error {
	// check if in project and have api folder
	info, err := os.Stat("api")
	if err != nil || !info.IsDir() {
		return fmt.Errorf("folder api not found, run this command inside a project created by gopg")
	}

	// check if module exists
	target := filepath.Join("api", cfg.Name)
	_, err = os.Stat(target)
	if err == nil {
		return fmt.Errorf("module %s already exists", cfg.Name)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to check folder %s: %w", target, err)
	}

	// copy module folder
	return copyTemplateFolder("module", target, cfg)
}
