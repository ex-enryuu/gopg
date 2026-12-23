package generator

import (
	"fmt"
	"os/exec"
)

func TidyProject(dir string) error {
	// go mod tidy
	tidy := exec.Command("go", "mod", "tidy")
	tidy.Dir = dir
	if output, err := tidy.CombinedOutput(); err != nil {
		return fmt.Errorf("go mod tidy failed: %w\n%s", err, output)
	}

	frmt := exec.Command("go", "fmt", "./...")
	frmt.Dir = dir
	if output, err := frmt.CombinedOutput(); err != nil {
		return fmt.Errorf("go fmt failed: %w\n%s", err, output)
	}

	return nil
}
