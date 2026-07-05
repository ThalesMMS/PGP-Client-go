package main

import (
	"path/filepath"
	"testing"
)

func TestMacOSExtensionScaffoldMatchesReleaseContract(t *testing.T) {
	root := filepath.Join("..", "..")
	if err := run(root); err != nil {
		t.Fatal(err)
	}
}
