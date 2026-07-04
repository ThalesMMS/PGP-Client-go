package ui

import (
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func revealPath(path string) error {
	name, args, err := revealCommand(runtime.GOOS, path)
	if err != nil {
		return err
	}
	return exec.Command(name, args...).Start()
}

func revealCommand(goos, path string) (string, []string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", nil, errors.New("no output file to reveal")
	}
	switch goos {
	case "darwin":
		return "open", []string{"-R", path}, nil
	case "windows":
		return "explorer", []string{"/select," + path}, nil
	default:
		return "xdg-open", []string{filepath.Dir(path)}, nil
	}
}
