package repository

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNewJourneysRepositoryMissingDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	_, errs := NewJourneysRepository(dir, false)

	missing := make(map[string]bool)
	for _, err := range errs {
		var pathErr *os.PathError
		if errors.As(err, &pathErr) && errors.Is(err, os.ErrNotExist) {
			missing[filepath.Base(pathErr.Path)] = true
		}
	}
	for _, file := range []string{"agency.txt", "shapes.txt", "municipalities.txt"} {
		if !missing[file] {
			t.Errorf("expected a missing file error for %s, got %v", file, errs)
		}
	}
}

func TestNewJourneysRepositoryLoadsFilesAfterOpenError(t *testing.T) {
	dir := t.TempDir()
	routes := "route_id,route_short_name,route_long_name,route_type\nR1,1,First,3\n"
	if err := os.WriteFile(filepath.Join(dir, "routes.txt"), []byte(routes), 0600); err != nil {
		t.Fatal(err)
	}

	repo, errs := NewJourneysRepository(dir, true)
	if len(errs) == 0 {
		t.Error("expected errors for missing files")
	}
	if line := repo.Lines.ById["R1"]; line == nil || line.Name != "1" {
		t.Errorf("expected line 1 from routes.txt, got %v", line)
	}
}
