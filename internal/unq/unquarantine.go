package unq

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var ErrInvalidTargetPath = errors.New("le chemin doit pointer vers un .app ou un binaire exécutable")

type TargetKind string

const (
	TargetApp    TargetKind = "app"
	TargetBinary TargetKind = "bin"
)

func ValidateTargetPath(path string) (TargetKind, error) {
	cleanPath := filepath.Clean(path)
	info, err := os.Stat(cleanPath)
	if err != nil {
		return "", err
	}

	if info.IsDir() {
		if strings.HasSuffix(strings.ToLower(cleanPath), ".app") {
			return TargetApp, nil
		}
		return "", ErrInvalidTargetPath
	}

	if info.Mode()&0o111 == 0 {
		return "", ErrInvalidTargetPath
	}

	return TargetBinary, nil
}

func XattrArgs(path string, kind TargetKind) []string {
	args := []string{"-d", "com.apple.quarantine", path}
	if kind == TargetApp {
		args = append([]string{"-r"}, args...)
	}
	return args
}

func RemoveQuarantine(path string, kind TargetKind, dryRun bool) error {
	args := XattrArgs(path, kind)

	if dryRun {
		fmt.Printf("• dry-run: xattr %s\n", strings.Join(quoteArgs(args), " "))
		return nil
	}

	cmd := exec.Command("xattr", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(output))
		if IsNoSuchXattr(msg) {
			return nil
		}

		if msg == "" {
			return err
		}
		return fmt.Errorf("%s: %w", msg, err)
	}

	return nil
}

func IsNoSuchXattr(msg string) bool {
	return strings.Contains(msg, "No such xattr")
}

func quoteArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		out = append(out, fmt.Sprintf("%q", a))
	}
	return out
}
