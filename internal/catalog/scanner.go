package catalog

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Item struct {
	Path      string
	Name      string
	Kind      Kind
	SourceDir string
	Added     time.Time
}

type Scanner struct {
	Verbose bool
}

func (s Scanner) Build(cfg Config) ([]Item, error) {
	cache, cacheFile, err := LoadCache()
	if err != nil {
		return nil, err
	}

	for _, sp := range cfg.ScanPaths {
		dir := ExpandPath(sp.Path)
		if err := s.scanDirectory(dir, sp.Kind, &cache); err != nil && s.Verbose {
			fmt.Fprintf(os.Stderr, "! scan ignoré (%s): %v\n", dir, err)
		}
	}

	if err := SaveCache(cache, cacheFile); err != nil && s.Verbose {
		fmt.Fprintf(os.Stderr, "! impossible de sauvegarder le cache: %v\n", err)
	}

	items := make([]Item, 0, len(cache.Entries))
	for _, e := range cache.Entries {
		if _, err := os.Stat(e.Path); err != nil {
			continue
		}
		items = append(items, Item{
			Path:      e.Path,
			Name:      e.Name,
			Kind:      e.Kind,
			SourceDir: e.SourceDir,
			Added:     time.Unix(e.AddedUnix, 0),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Added.Equal(items[j].Added) {
			return items[i].Name < items[j].Name
		}
		return items[i].Added.After(items[j].Added)
	})

	return items, nil
}

func (s Scanner) scanDirectory(dir string, kind Kind, cache *Cache) error {
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("pas un dossier")
	}

	dirKey := string(kind) + ":" + dir
	dirMod := info.ModTime().Unix()
	if st, ok := cache.Dirs[dirKey]; ok && st.ModUnix == dirMod {
		if s.Verbose {
			fmt.Printf("• cache hit: %s\n", dir)
		}
		return nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	seen := map[string]struct{}{}
	for _, de := range entries {
		fullPath := filepath.Join(dir, de.Name())
		ok, modUnix := isCandidate(fullPath, de, kind)
		if !ok {
			continue
		}
		seen[fullPath] = struct{}{}

		cached, found := cache.Entries[fullPath]
		if found && cached.ModUnix == modUnix && cached.Kind == kind {
			continue
		}

		addedAt := queryDateAdded(fullPath)
		if addedAt.IsZero() {
			addedAt = time.Unix(modUnix, 0)
		}

		cache.Entries[fullPath] = EntryCache{
			Path:      fullPath,
			Name:      filepath.Base(fullPath),
			Kind:      kind,
			SourceDir: dir,
			AddedUnix: addedAt.Unix(),
			ModUnix:   modUnix,
		}
	}

	for path, entry := range cache.Entries {
		if entry.SourceDir != dir {
			continue
		}
		if _, ok := seen[path]; !ok {
			delete(cache.Entries, path)
		}
	}

	cache.Dirs[dirKey] = DirectoryScan{ModUnix: dirMod}
	if s.Verbose {
		fmt.Printf("• scan: %s (%d items)\n", dir, len(seen))
	}
	return nil
}

func isCandidate(fullPath string, de os.DirEntry, kind Kind) (bool, int64) {
	name := de.Name()
	if strings.HasPrefix(name, ".") {
		return false, 0
	}

	info, err := os.Stat(fullPath)
	if err != nil {
		return false, 0
	}

	switch kind {
	case KindApp:
		if info.IsDir() && strings.HasSuffix(strings.ToLower(name), ".app") {
			return true, info.ModTime().Unix()
		}
		return false, 0
	case KindBinary:
		if info.IsDir() {
			return false, 0
		}
		if info.Mode()&0o111 == 0 {
			return false, 0
		}
		return true, info.ModTime().Unix()
	default:
		return false, 0
	}
}

func queryDateAdded(path string) time.Time {
	out, err := exec.Command("mdls", "-name", "kMDItemDateAdded", "-raw", path).Output()
	if err != nil {
		return time.Time{}
	}
	s := strings.TrimSpace(string(out))
	if s == "" || s == "(null)" {
		return time.Time{}
	}

	layouts := []string{
		"2006-01-02 15:04:05 -0700",
		"2006-01-02 15:04:05 +0000",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t
		}
	}

	return time.Time{}
}
