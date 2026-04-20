package catalog

import (
	"os"
	"path/filepath"
	"strings"
)

func DisplayPath(p string) string {
	if p == "" {
		return p
	}
	clean := filepath.Clean(p)
	home, err := os.UserHomeDir()
	if err == nil {
		home = filepath.Clean(home)
		if clean == home {
			return "~"
		}
		prefix := home + string(os.PathSeparator)
		if strings.HasPrefix(clean, prefix) {
			return "~/" + strings.TrimPrefix(clean, prefix)
		}
	}
	return clean
}
