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

func TestSignReleaseDryRunSignsShareEncryptHelperBeforeApp(t *testing.T) {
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

	helper := filepath.Join(app, "Contents", "Helpers", "pgp-client-cli")
	helperSign := "codesign --force --timestamp --options runtime --sign 'Developer ID Application: Test' '" + helper + "'"
	appSign := "codesign --force --timestamp --options runtime --entitlements macos/entitlements/PGPClient.entitlements --sign 'Developer ID Application: Test' '" + app + "'"
	helperIndex := strings.Index(output, helperSign)
	if helperIndex == -1 {
		t.Fatalf("dry-run output missing helper signing command:\n%s", output)
	}
	appIndex := strings.Index(output, appSign)
	if appIndex == -1 {
		t.Fatalf("dry-run output missing app signing command:\n%s", output)
	}
	if helperIndex > appIndex {
		t.Fatalf("helper signing command appeared after app signing:\n%s", output)
	}
}

func TestSignReleaseFailsBeforeCodesignWhenIdentityIsMissing(t *testing.T) {
	root := repoRoot(t)
	app := fakeAppBundle(t)
	binDir := t.TempDir()
	codesignLog := filepath.Join(t.TempDir(), "codesign.log")
	writeFakeTool(t, binDir, "uname", `#!/bin/sh
echo Darwin
`)
	writeFakeTool(t, binDir, "security", `#!/bin/sh
echo "  1) ABCDEF0123456789 \"Developer ID Application: Other Team (OTHERID)\""
`)
	writeFakeTool(t, binDir, "codesign", `#!/bin/sh
echo "$@" >> "$CODESIGN_LOG"
exit 0
`)

	script := filepath.Join(root, "scripts", "macos", "sign-release.sh")
	cmd := exec.Command(
		"sh",
		script,
		"--skip-notarization",
		"--app",
		app,
		"--identity",
		"Developer ID Application: Missing Team (MISSID)",
	)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"), "CODESIGN_LOG="+codesignLog)
	outputBytes, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("sign-release succeeded with missing identity; output:\n%s", outputBytes)
	}
	output := string(outputBytes)
	if !strings.Contains(output, "signing identity not found: Developer ID Application: Missing Team (MISSID)") {
		t.Fatalf("missing identity error not reported:\n%s", output)
	}
	if _, err := os.Stat(codesignLog); !os.IsNotExist(err) {
		t.Fatalf("codesign was called before identity validation, stat err = %v", err)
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

func TestValidateSignedRuntimeDryRunChecksAppExtensionsAndAppGroup(t *testing.T) {
	root := repoRoot(t)
	app := fakeAppBundle(t)
	container := filepath.Join(t.TempDir(), "Group Containers", "group.com.thalesmms.pgpclientgo.shared")
	script := filepath.Join(root, "scripts", "macos", "validate-signed-runtime.sh")
	cmd := exec.Command("sh", script, "--dry-run", "--app", app, "--shared-container", container)
	cmd.Dir = root
	outputBytes, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("dry-run failed: %v\n%s", err, outputBytes)
	}
	output := string(outputBytes)

	for _, want := range []string{
		"codesign --verify --deep --strict --verbose=2 '" + app + "'",
		"codesign -d --entitlements :- '" + app + "'",
		"/usr/libexec/PlistBuddy -c 'Print :com.apple.security.app-sandbox'",
		"/usr/libexec/PlistBuddy -c 'Print :com.apple.security.application-groups:0'",
		"spctl -a -t exec -vv '" + app + "'",
		"pluginkit -m -A -D -v -i com.thalesmms.pgpclientgo.findersync",
		"grep -F com.thalesmms.pgpclientgo.findersync",
		"qlmanage -m plugins",
		"grep -F com.thalesmms.pgpclientgo.quicklook",
		"grep -F com.thalesmms.pgpclientgo.thumbnail",
		"pluginkit -m -A -D -v -i com.thalesmms.pgpclientgo.share",
		"grep -F com.thalesmms.pgpclientgo.share",
		"test -s '" + filepath.Join(container, "keys.pgp") + "'",
		"test -x '" + filepath.Join(app, "Contents", "Helpers", "pgp-client-cli") + "'",
		"codesign --verify --strict --verbose=2 '" + filepath.Join(app, "Contents", "Helpers", "pgp-client-cli") + "'",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("dry-run output missing %q:\n%s", want, output)
		}
	}
	for _, target := range []string{"FinderSyncExtension", "QuickLookExtension", "ThumbnailExtension", "ShareExtension"} {
		extensionPath := filepath.Join(app, "Contents", "PlugIns", target+".appex")
		for _, want := range []string{
			"codesign --verify --strict --verbose=2 '" + extensionPath + "'",
			"codesign -d --entitlements :- '" + extensionPath + "'",
			"/usr/libexec/PlistBuddy -c 'Print :com.apple.security.app-sandbox'",
		} {
			if !strings.Contains(output, want) {
				t.Fatalf("dry-run output missing %s check %q:\n%s", target, want, output)
			}
		}
	}
}

func TestValidateSignedRuntimeDryRunCanExerciseShareHelper(t *testing.T) {
	root := repoRoot(t)
	app := fakeAppBundle(t)
	tempDir := t.TempDir()
	container := filepath.Join(tempDir, "Group Containers", "group.com.thalesmms.pgpclientgo.shared")
	input := filepath.Join(tempDir, "Shared Document.txt")
	output := filepath.Join(tempDir, "Shared Document.txt.gpg")
	recipient := "0123456789ABCDEF0123456789ABCDEF01234567"
	script := filepath.Join(root, "scripts", "macos", "validate-signed-runtime.sh")
	cmd := exec.Command(
		"sh",
		script,
		"--dry-run",
		"--app",
		app,
		"--shared-container",
		container,
		"--share-smoke-recipient",
		recipient,
		"--share-smoke-input",
		input,
	)
	cmd.Dir = root
	outputBytes, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("dry-run failed: %v\n%s", err, outputBytes)
	}
	dryRun := string(outputBytes)

	helper := filepath.Join(app, "Contents", "Helpers", "pgp-client-cli")
	keys := filepath.Join(container, "keys.pgp")
	want := "'" + helper + "' share-encrypt --keys '" + keys + "' --recipient " + recipient + " '" + input + "' '" + output + "'"
	if !strings.Contains(dryRun, want) {
		t.Fatalf("dry-run output missing share helper smoke command %q:\n%s", want, dryRun)
	}
}

func TestCaptureReleaseEvidenceDryRunRecordsSignedRuntimeArtifacts(t *testing.T) {
	root := repoRoot(t)
	app := fakeAppBundle(t)
	tempDir := t.TempDir()
	evidenceDir := filepath.Join(tempDir, "Release Evidence")
	container := filepath.Join(tempDir, "Group Containers", "group.com.thalesmms.pgpclientgo.shared")
	input := filepath.Join(tempDir, "Shared Document.txt")
	dmg := filepath.Join(tempDir, "PGP Client.dmg")
	recipient := "0123456789ABCDEF0123456789ABCDEF01234567"
	script := filepath.Join(root, "scripts", "macos", "capture-release-evidence.sh")
	cmd := exec.Command(
		"sh",
		script,
		"--dry-run",
		"--app",
		app,
		"--output-dir",
		evidenceDir,
		"--shared-container",
		container,
		"--dmg",
		dmg,
		"--notary-profile",
		"pgp-client-notary",
		"--share-smoke-recipient",
		recipient,
		"--share-smoke-input",
		input,
	)
	cmd.Dir = root
	outputBytes, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("dry-run failed: %v\n%s", err, outputBytes)
	}
	output := string(outputBytes)

	for _, want := range []string{
		"mkdir -p '" + evidenceDir + "'",
		"git rev-parse HEAD > '" + filepath.Join(evidenceDir, "git-head.txt") + "' 2>&1",
		"git status --short > '" + filepath.Join(evidenceDir, "git-status.txt") + "' 2>&1",
		"security find-identity -v -p codesigning > '" + filepath.Join(evidenceDir, "signing-identities.txt") + "' 2>&1",
		"codesign -dv --verbose=4 '" + app + "' > '" + filepath.Join(evidenceDir, "codesign-app.txt") + "' 2>&1",
		"xcrun stapler validate '" + app + "' > '" + filepath.Join(evidenceDir, "stapler-app.txt") + "' 2>&1",
		"spctl -a -t exec -vv '" + app + "' > '" + filepath.Join(evidenceDir, "gatekeeper-app.txt") + "' 2>&1",
		"pluginkit -m -A -D -v -i com.thalesmms.pgpclientgo.findersync > '" + filepath.Join(evidenceDir, "pluginkit-findersync.txt") + "' 2>&1",
		"qlmanage -m plugins > '" + filepath.Join(evidenceDir, "qlmanage-plugins.txt") + "' 2>&1",
		"scripts/macos/validate-signed-runtime.sh --app '" + app + "' --shared-container '" + container + "' --share-smoke-recipient " + recipient + " --share-smoke-input '" + input + "' > '" + filepath.Join(evidenceDir, "validate-signed-runtime.log") + "' 2>&1",
		"xcrun notarytool history --keychain-profile pgp-client-notary > '" + filepath.Join(evidenceDir, "notary-history.txt") + "' 2>&1",
		"xcrun stapler validate '" + dmg + "' > '" + filepath.Join(evidenceDir, "stapler-dmg.txt") + "' 2>&1",
		"spctl -a -t open --context context:primary-signature -vv '" + dmg + "' > '" + filepath.Join(evidenceDir, "gatekeeper-dmg.txt") + "' 2>&1",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("dry-run output missing %q:\n%s", want, output)
		}
	}
}

func TestBuildExtensionsCreatesExecutableExtensionBinaries(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "scripts", "macos", "build-extensions.sh"))
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"extern int NSExtensionMain(int argc, char **argv);",
		"swiftc -emit-executable",
		"-application-extension",
		"\"$EXTENSION_MAIN\"",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("build-extensions.sh missing %q", want)
		}
	}
	if strings.Contains(script, "swiftc -emit-library") {
		t.Fatal("build-extensions.sh must not build .appex binaries as dynamic libraries; codesign cannot embed extension entitlements there")
	}
}

func TestValidatePackageRunsNativeHandoffRegressionTests(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "scripts", "macos", "validate-package.sh"))
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"go test -count=1 -tags ci ./internal/ui",
		"TestNewDesktopDeliversPendingFinderSyncErrors",
		"TestOpenInitialPathsPreservesPlaintextBatch",
		"TestOpenInitialPathsPreservesEncryptedBatch",
		"TestOpenPathAppliesShareExtensionRecipientHandoff",
		"TestOpenPathAppliesShareExtensionMultiFileHandoff",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("validate-package.sh missing %q", want)
		}
	}
}

func TestPackageScriptsEmbedShareEncryptHelper(t *testing.T) {
	root := repoRoot(t)
	for _, relative := range []string{
		filepath.Join("scripts", "package.sh"),
		filepath.Join("scripts", "macos", "validate-package.sh"),
	} {
		data, err := os.ReadFile(filepath.Join(root, relative))
		if err != nil {
			t.Fatal(err)
		}
		script := string(data)
		for _, want := range []string{
			"Contents/Helpers",
			"pgp-client-cli",
		} {
			if !strings.Contains(script, want) {
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}
}

func TestManualReleaseGuideCoversSystemIntegrationGates(t *testing.T) {
	root := repoRoot(t)
	matrixPath := filepath.Join(root, "docs", "RELEASE_TEST_MATRIX.md")
	guidePath := filepath.Join(root, "docs", "MANUAL_TESTING_GUIDE.md")
	matrixBytes, err := os.ReadFile(matrixPath)
	if err != nil {
		t.Fatal(err)
	}
	guideBytes, err := os.ReadFile(guidePath)
	if err != nil {
		t.Fatal(err)
	}
	matrix := string(matrixBytes)
	guide := string(guideBytes)

	for _, want := range []string{
		"docs/MANUAL_TESTING_GUIDE.md",
		"make validate-macos",
		"make validate-macos-release",
		"make validate-macos-runtime",
		"scripts/macos/capture-release-evidence.sh",
		"EXT-FINDER-1.1",
		"EXT-QL-1.1",
		"EXT-THUMB-1.1",
		"EXT-SHARE-1.1",
		"QA-SIGNOFF",
	} {
		if !strings.Contains(matrix, want) {
			t.Fatalf("%s missing %q", matrixPath, want)
		}
	}
	for _, want := range []string{
		"Release target: PGP Client Go macOS signed candidate",
		"QA lead approved this run for release consideration",
		"PGP_CLIENT_GO_APP_GROUP_CONTAINER",
		"scripts/macos/validate-signed-runtime.sh",
		"scripts/macos/capture-release-evidence.sh",
		"--share-smoke-recipient",
		"CORE-KEY-1.1",
		"CORE-ENCDEC-1.1",
		"CORE-SIGNVERIFY-1.1",
		"CORE-SVC-1.1",
		"CORE-BACKUP-1.1",
		"EXT-FINDER-1.1",
		"EXT-QL-1.1",
		"EXT-THUMB-1.1",
		"EXT-SHARE-1.1",
		"QA-SIGNOFF",
	} {
		if !strings.Contains(guide, want) {
			t.Fatalf("%s missing %q", guidePath, want)
		}
	}
}

func TestAppStoreSubmissionArtifactsCoverPrivacyExportAndScreenshots(t *testing.T) {
	root := repoRoot(t)
	requiredDocs := map[string][]string{
		filepath.Join("docs", "APP_PRIVACY_ANSWERS.md"): {
			"PGP Client Go App Privacy Answers",
			"Do not select \"No, we do not collect data from this app.\"",
			"Contact Info",
			"User Content",
			"Search History",
			"Identifiers",
			"keyserver",
			"group.com.thalesmms.pgpclientgo.shared",
			"macos/PrivacyInfo.xcprivacy",
			"no analytics SDKs",
		},
		filepath.Join("docs", "EXPORT_COMPLIANCE.md"): {
			"PGP Client Go Export Compliance",
			"usesEncryption",
			"exempt",
			"containsProprietaryCryptography",
			"containsThirdPartyCryptography",
			"OpenPGP",
			"Argon2id",
			"AES-256-GCM",
			"ITSAppUsesNonExemptEncryption = YES",
			"France",
		},
		filepath.Join("docs", "APP_STORE_ASSETS.md"): {
			"PGP Client Go App Store Assets",
			"app-store-assets/screenshots/",
			"light/",
			"dark/",
			"01-key-list-light.png",
			"07-settings-dark.png",
			"1280x800",
			"2880x1800",
			"signed release candidate",
			"Finder and Share Extension Integration (Optional)",
		},
	}
	for relative, wants := range requiredDocs {
		data, err := os.ReadFile(filepath.Join(root, relative))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "APP_STORE_LISTING.md"): {
			"docs/APP_PRIVACY_ANSWERS.md",
			"docs/EXPORT_COMPLIANCE.md",
			"docs/APP_STORE_ASSETS.md",
		},
		filepath.Join("docs", "PRIVACY_COMPLIANCE.md"): {
			"docs/APP_PRIVACY_ANSWERS.md",
			"docs/EXPORT_COMPLIANCE.md",
			"docs/APP_STORE_ASSETS.md",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"docs/APP_PRIVACY_ANSWERS.md",
			"docs/EXPORT_COMPLIANCE.md",
			"docs/APP_STORE_ASSETS.md",
		},
	}
	for relative, wants := range referencingDocs {
		data, err := os.ReadFile(filepath.Join(root, relative))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Fatalf("%s missing reference to %q", relative, want)
			}
		}
	}
}

func TestMakefileExposesReleaseEvidenceCaptureTarget(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	makefile := string(data)
	if !strings.Contains(makefile, "capture-macos-release-evidence") {
		t.Fatalf("Makefile missing capture-macos-release-evidence target")
	}
	if !strings.Contains(makefile, "scripts/macos/capture-release-evidence.sh") {
		t.Fatalf("Makefile target does not run release evidence capture script")
	}
}

func TestMakefileExposesSignedRuntimeValidationTarget(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	makefile := string(data)
	if !strings.Contains(makefile, "validate-macos-runtime") {
		t.Fatalf("Makefile missing validate-macos-runtime target")
	}
	if !strings.Contains(makefile, "scripts/macos/validate-signed-runtime.sh") {
		t.Fatalf("Makefile target does not run signed runtime validation script")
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
	helper := filepath.Join(app, "Contents", "Helpers", "pgp-client-cli")
	if err := os.MkdirAll(filepath.Dir(helper), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(helper, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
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

func writeFakeTool(t *testing.T, dir, name, script string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}
