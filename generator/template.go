package generator

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	cnst "github.com/ex-enryuu/gopg/constants"
	tmpl "github.com/ex-enryuu/gopg/templates"
)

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
