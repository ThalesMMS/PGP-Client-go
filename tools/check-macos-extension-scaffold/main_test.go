package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMacOSExtensionScaffoldMatchesReleaseContract(t *testing.T) {
	root := filepath.Join("..", "..")
	if err := run(root); err != nil {
		t.Fatal(err)
	}
}

func TestMacOSExtensionBuildScriptIsPresent(t *testing.T) {
	root := filepath.Join("..", "..")
	path := filepath.Join(root, "scripts", "macos", "build-extensions.sh")
	if info, err := os.Stat(path); err != nil {
		t.Fatal(err)
	} else if info.Mode()&0o111 == 0 {
		t.Fatalf("%s is not executable", path)
	}
}
