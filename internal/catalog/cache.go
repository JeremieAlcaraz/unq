package catalog

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Cache struct {
	Entries map[string]EntryCache    `json:"entries"`
	Dirs    map[string]DirectoryScan `json:"dirs"`
}

type EntryCache struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Kind      Kind   `json:"kind"`
	SourceDir string `json:"source_dir"`
	AddedUnix int64  `json:"added_unix"`
	ModUnix   int64  `json:"mod_unix"`
}

type DirectoryScan struct {
	ModUnix int64 `json:"mod_unix"`
}

func cachePath() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "unq", "cache.json"), nil
}

func LoadCache() (Cache, string, error) {
	p, err := cachePath()
	if err != nil {
		return Cache{}, "", err
	}
	c := Cache{Entries: map[string]EntryCache{}, Dirs: map[string]DirectoryScan{}}

	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return c, p, nil
	}
	if err != nil {
		return Cache{}, "", err
	}

	if err := json.Unmarshal(data, &c); err != nil {
		return Cache{}, "", err
	}
	if c.Entries == nil {
		c.Entries = map[string]EntryCache{}
	}
	if c.Dirs == nil {
		c.Dirs = map[string]DirectoryScan{}
	}
	return c, p, nil
}

func SaveCache(c Cache, p string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}
