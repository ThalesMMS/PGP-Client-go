//go:build ci

package ui

import "testing"

func TestRevealCommandForPlatforms(t *testing.T) {
	for _, tt := range []struct {
		name     string
		goos     string
		path     string
		wantName string
		wantArgs []string
	}{
		{name: "macOS", goos: "darwin", path: "/tmp/result.gpg", wantName: "open", wantArgs: []string{"-R", "/tmp/result.gpg"}},
		{name: "Windows", goos: "windows", path: `C:\tmp\result.gpg`, wantName: "explorer", wantArgs: []string{`/select,C:\tmp\result.gpg`}},
		{name: "Linux", goos: "linux", path: "/tmp/result.gpg", wantName: "xdg-open", wantArgs: []string{"/tmp"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			gotName, gotArgs, err := revealCommand(tt.goos, tt.path)
			if err != nil {
				t.Fatal(err)
			}
			if gotName != tt.wantName || !equalStrings(gotArgs, tt.wantArgs) {
				t.Fatalf("command = %q %v, want %q %v", gotName, gotArgs, tt.wantName, tt.wantArgs)
			}
		})
	}
}

func TestRevealCommandRejectsEmptyPath(t *testing.T) {
	if _, _, err := revealCommand("darwin", " "); err == nil {
		t.Fatal("expected empty path error")
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
