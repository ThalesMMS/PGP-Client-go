package releasechecks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSignReleaseDryRunSignsNestedExtensionsBeforeApp(t *testing.T) {
	root := repoRoot(t)
	app := fakeAppBundle(t)
	script := filepath.Join(root, "scripts", "macos", "sign-release.sh")
	cmd := exec.Command("sh", script, "--dry-run", "--skip-notarization", "--app", app)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "MACOS_SIGN_IDENTITY=Developer ID Application: Test")
	outputBytes, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("dry-run failed: %v\n%s", err, outputBytes)
	}
	output := string(outputBytes)

	appSign := "codesign --force --timestamp --options runtime --entitlements macos/entitlements/PGPClient.entitlements --sign 'Developer ID Application: Test' '" + app + "'"
	if !strings.Contains(output, appSign) {
		t.Fatalf("dry-run output missing app signing command:\n%s", output)
	}
	appIndex := strings.Index(output, appSign)
	for _, target := range []string{"FinderSyncExtension", "QuickLookExtension", "ThumbnailExtension", "ShareExtension"} {
		extensionPath := filepath.Join(app, "Contents", "PlugIns", target+".appex")
		entitlements := filepath.Join("macos", "extensions", target, target+".entitlements")
		want := "codesign --force --timestamp --options runtime --entitlements " + entitlements + " --sign 'Developer ID Application: Test' '" + extensionPath + "'"
		index := strings.Index(output, want)
		if index == -1 {
			t.Fatalf("dry-run output missing %s signing command:\n%s", target, output)
		}
		if index > appIndex {
			t.Fatalf("%s signing command appeared after app signing:\n%s", target, output)
		}
	}
}

func TestSignReleaseDryRunIncludesNotarizationWhenConfigured(t *testing.T) {
	root := repoRoot(t)
	app := fakeAppBundle(t)
	script := filepath.Join(root, "scripts", "macos", "sign-release.sh")
	cmd := exec.Command("sh", script, "--dry-run", "--app", app, "--notary-profile", "pgp-client-notary")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "MACOS_SIGN_IDENTITY=Developer ID Application: Test")
	outputBytes, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("dry-run failed: %v\n%s", err, outputBytes)
	}
	output := string(outputBytes)

	for _, want := range []string{
		"xcrun notarytool submit",
		"--keychain-profile pgp-client-notary",
		"xcrun stapler staple",
		"spctl -a -t exec -vv",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("dry-run output missing %q:\n%s", want, output)
		}
	}
}

func TestSignReleaseDryRunCanCreateAndNotarizeDMG(t *testing.T) {
	root := repoRoot(t)
	app := fakeAppBundle(t)
	dmg := filepath.Join(t.TempDir(), "PGP Client.dmg")
	script := filepath.Join(root, "scripts", "macos", "sign-release.sh")
	cmd := exec.Command("sh", script, "--dry-run", "--app", app, "--dmg", dmg, "--notary-profile", "pgp-client-notary")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "MACOS_SIGN_IDENTITY=Developer ID Application: Test")
	outputBytes, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("dry-run failed: %v\n%s", err, outputBytes)
	}
	output := string(outputBytes)

	for _, want := range []string{
		"hdiutil create -volname 'PGP Client' -srcfolder '" + app + "' -ov -format UDZO '" + dmg + "'",
		"xcrun notarytool submit '" + dmg + "' --keychain-profile pgp-client-notary --wait",
		"xcrun stapler staple '" + dmg + "'",
		"xcrun stapler validate '" + dmg + "'",
		"spctl -a -t open --context context:primary-signature -vv '" + dmg + "'",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("dry-run output missing %q:\n%s", want, output)
		}
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func fakeAppBundle(t *testing.T) string {
	t.Helper()
	app := filepath.Join(t.TempDir(), "PGP Client.app")
	for _, target := range []string{"FinderSyncExtension", "QuickLookExtension", "ThumbnailExtension", "ShareExtension"} {
		executable := filepath.Join(app, "Contents", "PlugIns", target+".appex", "Contents", "MacOS", target)
		if err := os.MkdirAll(filepath.Dir(executable), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(executable, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return app
}
