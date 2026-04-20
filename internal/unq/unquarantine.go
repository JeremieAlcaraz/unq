package unq

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var ErrInvalidAppPath = errors.New("le chemin doit pointer vers un bundle .app")

func ValidateAppPath(path string) error {
	cleanPath := filepath.Clean(path)
	if !strings.HasSuffix(strings.ToLower(cleanPath), ".app") {
		return ErrInvalidAppPath
	}

	info, err := os.Stat(cleanPath)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("%w: %s n'est pas un dossier", ErrInvalidAppPath, cleanPath)
	}

	return nil
}

func RemoveQuarantine(path string) error {
	cmd := exec.Command("xattr", "-r", "-d", "com.apple.quarantine", path)
	output, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(output))
		if strings.Contains(msg, "No such xattr") {
			return nil
		}

		if msg == "" {
			return err
		}
		return fmt.Errorf("%s: %w", msg, err)
	}

	return nil
}
