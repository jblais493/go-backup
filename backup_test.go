package main

import (
	"path/filepath"
	"testing"
)

// Your first real test - simple and useful
func TestBackupDestinationPath(t *testing.T) {
	dest := BackupDestination{
		Name:  "T7 Shield",
		Path:  "/run/media/joshua/T7 Shield",
		Label: "T7 Shield",
	}

	src := BackupSource{
		Name: "Revere",
		Path: "/home/joshua/Revere",
	}

	// This is what backup() function does
	destPath := filepath.Join(dest.Path, src.Name)

	expected := "/run/media/joshua/T7 Shield/Revere"
	if destPath != expected {
		t.Errorf("got %q, want %q", destPath, expected)
	}

	t.Logf("✓ Correctly constructed: %s", destPath)
}
