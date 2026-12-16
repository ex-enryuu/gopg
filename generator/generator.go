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
	"github.com/ex-enryuu/gopg/generator/model"
	tmpl "github.com/ex-enryuu/gopg/templates"
)

func GenerateProject(cfg model.ProjectConfig) error {
	// check folder
	if _, err := os.Stat(cfg.Name); err == nil {
		return fmt.Errorf("folder %s already exists", cfg.Name)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to check folder %s:%w", cfg.Name, err)
	}

	return generateFromTemplate(cfg)
}

func generateFromTemplate(cfg model.ProjectConfig) error {

	// telusuri semua isi dari folder "project" di dalam folder templates
	return fs.WalkDir(
		tmpl.FS,   // -> membaca folder templates
		"project", // -> membaca semua isi folder "project"
		func(path string, dir fs.DirEntry, err error) error {

			// check WalkDir gagal membaca folder atau file
			if err != nil {
				return err
			}

			// untuk setiap file atau folder yang ditemukan, membuang path project/
			relPath := strings.TrimPrefix(path, "project")
			relPath = strings.TrimPrefix(relPath, "/")

			// gabungkan ke dalam project yang di generate
			targetPath := filepath.Join(cfg.Name, filepath.FromSlash(relPath))

			if dir.IsDir() {
				if err := os.MkdirAll(targetPath, cnst.FolderPermission); err != nil {
					return fmt.Errorf("failed to create folder %s: %w", targetPath, err)
				}
				return nil
			}

			// read file dari folder templates/
			content, err := fs.ReadFile(tmpl.FS, path)
			if err != nil {
				return fmt.Errorf("failed to read template %s: %w", path, err)
			}

			if strings.HasSuffix(path, ".tmpl") {
				content, err = renderTemplate(path, content, cfg)
				if err != nil {
					return err
				}
			}

			// menghapus kata .tmpl
			targetPath = strings.TrimSuffix(targetPath, ".tmpl")

			// create file ke folder project
			if err := os.WriteFile(targetPath, content, cnst.FilePermission); err != nil {
				return fmt.Errorf("failed to create file %s: %w", targetPath, err)
			}

			return nil
		},
	)
}

// Mengisi {{...}} di dalam file
func renderTemplate(name string, content []byte, cfg model.ProjectConfig) ([]byte, error) {

	// mengubah isi file menjadi template
	t, err := template.New(name).Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template %s: %w", name, err)
	}

	// mengisi template dengan Name dari cfg
	var buf bytes.Buffer
	if err = t.Execute(&buf, cfg); err != nil {
		return nil, fmt.Errorf("failed to render template %s: %w", name, err)
	}

	return buf.Bytes(), nil
}
