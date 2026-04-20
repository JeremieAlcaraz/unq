package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunUsageWhenTooManyArgs(t *testing.T) {
	if got := run([]string{"a", "b"}); got != exitUsage {
		t.Fatalf("expected %d, got %d", exitUsage, got)
	}
}

func TestRunPathNotFound(t *testing.T) {
	if got := run([]string{"/tmp/definitely-missing-app-123456.app"}); got != exitPathNotFound {
		t.Fatalf("expected %d, got %d", exitPathNotFound, got)
	}
}

func TestRunInvalidTarget(t *testing.T) {
	tmp := t.TempDir()
	file := filepath.Join(tmp, "foo.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := run([]string{file}); got != exitInvalidTargetPath {
		t.Fatalf("expected %d, got %d", exitInvalidTargetPath, got)
	}
}
