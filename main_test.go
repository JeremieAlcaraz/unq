package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunUsageWhenNoArgs(t *testing.T) {
	if got := run(nil); got != exitUsage {
		t.Fatalf("expected %d, got %d", exitUsage, got)
	}
}

func TestRunPathNotFound(t *testing.T) {
	if got := run([]string{"/tmp/definitely-missing-app-123456.app"}); got != exitPathNotFound {
		t.Fatalf("expected %d, got %d", exitPathNotFound, got)
	}
}

func TestRunInvalidExtension(t *testing.T) {
	tmp := t.TempDir()
	file := filepath.Join(tmp, "foo.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := run([]string{file}); got != exitInvalidAppBundle {
		t.Fatalf("expected %d, got %d", exitInvalidAppBundle, got)
	}
}
