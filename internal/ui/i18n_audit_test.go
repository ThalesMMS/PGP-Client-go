//go:build ci

package ui

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestHardcodedUIStringAuditPasses(t *testing.T) {
	tool := filepath.Join("..", "..", "tools", "check-hardcoded-ui-strings")
	cmd := exec.Command("go", "run", tool)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("hard-coded UI string audit failed: %v\n%s", err, output)
	}
}
