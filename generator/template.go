package generator

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	cnst "github.com/ex-enryuu/gopg/constants"
	"github.com/ex-enryuu/gopg/model"
	tmpl "github.com/ex-enryuu/gopg/templates"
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

	if err := os.WriteFile(envPath, content, cnst.FilePermission); err != nil {
		return fmt.Errorf("failed to create %s: %w", envPath, err)
	}
	return nil
}

func copyTemplateFolder(source string, target string, data any) error {
	return fs.WalkDir(
		tmpl.FS,
		source,
		func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			relPath := strings.TrimPrefix(path, source)
			relPath = strings.TrimPrefix(relPath, "/")
			targetPath := filepath.Join(target, filepath.FromSlash(relPath))

			if entry.IsDir() {
				if err := os.MkdirAll(targetPath, cnst.FolderPermission); err != nil {
					return fmt.Errorf("failed to create folder %s: %w", targetPath, err)
				}
				return nil
			}
			return createFile(path, targetPath, data)
		},
	)
}

func createFile(templatePath string, targetPath string, data any) error {
	content, err := fs.ReadFile(tmpl.FS, templatePath)
	if err != nil {
		return fmt.Errorf("failed to read template %s: %w", templatePath, err)
	}

	if strings.HasSuffix(templatePath, ".tmpl") {
		content, err = renderTemplate(templatePath, content, data)
		if err != nil {
			return err
		}
		targetPath = strings.TrimSuffix(targetPath, ".tmpl")
	}

	if err := os.WriteFile(targetPath, content, cnst.FilePermission); err != nil {
		return fmt.Errorf("failed to create file %s: %w", targetPath, err)
	}
	return nil
}

func renderTemplate(name string, content []byte, data any) ([]byte, error) {
	t, err := template.New(name).Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template %s: %w", name, err)
	}

	var buf bytes.Buffer
	if err = t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("failed to render template %s: %w", name, err)
	}

	return buf.Bytes(), nil
}
