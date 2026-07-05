package releasechecks

import (
	"image"
	"image/color"
	"image/png"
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
		filepath.Join("scripts", "macos", "check-release-contents.sh"),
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

func TestCheckReleaseContentsValidatesPackagedAppArtifacts(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "macos", "check-release-contents.sh")
	app := fakePackagedReleaseApp(t)
	runOK(t, root, "sh", script, "--app", app)

	missingPrivacy := fakePackagedReleaseApp(t)
	if err := os.Remove(filepath.Join(
		missingPrivacy,
		"Contents",
		"PlugIns",
		"ShareExtension.appex",
		"Contents",
		"Resources",
		"PrivacyInfo.xcprivacy",
	)); err != nil {
		t.Fatal(err)
	}
	runFails(t, root, "sh", script, "--app", missingPrivacy)
}

func TestCheckShareExtensionReleaseGuardValidatesSourceAndPackagedApp(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "macos", "check-shareextension-in-release.sh")

	runOK(t, root, "bash", script)

	app := fakePackagedReleaseApp(t)
	runOK(t, root, "bash", script, "--app", app)

	missingShare := fakePackagedReleaseApp(t)
	if err := os.RemoveAll(filepath.Join(missingShare, "Contents", "PlugIns", "ShareExtension.appex")); err != nil {
		t.Fatal(err)
	}
	runFails(t, root, "bash", script, "--app", missingShare)

	missingHelper := fakePackagedReleaseApp(t)
	if err := os.Remove(filepath.Join(missingHelper, "Contents", "Helpers", "pgp-client-cli")); err != nil {
		t.Fatal(err)
	}
	runFails(t, root, "bash", script, "--app", missingHelper)
}

func TestPrePushAndDocsReferenceShareExtensionReleaseGuard(t *testing.T) {
	root := repoRoot(t)
	prePush, err := os.ReadFile(filepath.Join(root, "scripts", "pre-push"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(prePush), "scripts/macos/check-shareextension-in-release.sh") {
		t.Fatal("scripts/pre-push missing Share Extension release guard")
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/macos/check-shareextension-in-release.sh",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/macos/check-shareextension-in-release.sh",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/macos/check-shareextension-in-release.sh",
		},
		filepath.Join("docs", "MACOS_INTEGRATION.md"): {
			"scripts/macos/check-shareextension-in-release.sh",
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
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}
}

func TestValidatePackageRunsReleaseContentsGuard(t *testing.T) {
	root := repoRoot(t)
	data, err := os.ReadFile(filepath.Join(root, "scripts", "macos", "validate-package.sh"))
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"scripts/macos/check-release-contents.sh",
		"--require-mach-o",
		"--app \"$APP_BUNDLE\"",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("validate-package.sh missing release contents guard %q", want)
		}
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/macos/check-release-contents.sh",
			"Contents/PlugIns",
			"PrivacyInfo.xcprivacy",
		},
		filepath.Join("docs", "MACOS_INTEGRATION.md"): {
			"scripts/macos/check-release-contents.sh",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/macos/check-release-contents.sh",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/macos/check-release-contents.sh",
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
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}
}

func TestCheckReleaseEntitlementsValidatesManifestSourceAndDrift(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "macos", "check-release-entitlements.sh")
	manifest := filepath.Join(root, "scripts", "macos", "entitlements-manifest.json")

	runOK(t, root, "sh", script, "--source", "--manifest", manifest)

	good := filepath.Join(t.TempDir(), "good")
	writeEntitlementFixtureSet(t, good, canonicalReleaseEntitlements(), "group.com.thalesmms.pgpclientgo.shared")
	runOK(t, root, "sh", script, "--plist-dir", good, "--manifest", manifest)

	thumbnailDrift := filepath.Join(t.TempDir(), "thumbnail-drift")
	thumbnailSpecs := canonicalReleaseEntitlements()
	thumbnailSpecs["ThumbnailExtension"] = append(thumbnailSpecs["ThumbnailExtension"], "com.apple.security.application-groups")
	writeEntitlementFixtureSet(t, thumbnailDrift, thumbnailSpecs, "group.com.thalesmms.pgpclientgo.shared")
	runFails(t, root, "sh", script, "--plist-dir", thumbnailDrift, "--manifest", manifest)

	wrongGroup := filepath.Join(t.TempDir(), "wrong-group")
	writeEntitlementFixtureSet(t, wrongGroup, canonicalReleaseEntitlements(), "group.example.wrong")
	runFails(t, root, "sh", script, "--plist-dir", wrongGroup, "--manifest", manifest)

	getTaskAllow := filepath.Join(t.TempDir(), "get-task-allow")
	getTaskSpecs := canonicalReleaseEntitlements()
	getTaskSpecs["PGPClient"] = append(getTaskSpecs["PGPClient"], "com.apple.security.get-task-allow")
	writeEntitlementFixtureSet(t, getTaskAllow, getTaskSpecs, "group.com.thalesmms.pgpclientgo.shared")
	runFails(t, root, "sh", script, "--plist-dir", getTaskAllow, "--manifest", manifest)

	unexpected := filepath.Join(t.TempDir(), "unexpected")
	unexpectedSpecs := canonicalReleaseEntitlements()
	unexpectedSpecs["RogueExtension"] = []string{"com.apple.security.app-sandbox"}
	writeEntitlementFixtureSet(t, unexpected, unexpectedSpecs, "group.com.thalesmms.pgpclientgo.shared")
	runFails(t, root, "sh", script, "--plist-dir", unexpected, "--manifest", manifest)
}

func TestValidationDocsAndPackageGateReferenceEntitlementManifest(t *testing.T) {
	root := repoRoot(t)
	validatePackage, err := os.ReadFile(filepath.Join(root, "scripts", "macos", "validate-package.sh"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"scripts/macos/check-release-entitlements.sh",
		"--source",
	} {
		if !strings.Contains(string(validatePackage), want) {
			t.Fatalf("validate-package.sh missing entitlement guard %q", want)
		}
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "SIGNING_REFERENCE.md"): {
			"scripts/macos/entitlements-manifest.json",
			"scripts/macos/check-release-entitlements.sh --source",
		},
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/macos/check-release-entitlements.sh",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/macos/check-release-entitlements.sh --source",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/macos/check-release-entitlements.sh",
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
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}
}

func TestCheckQuickLookScopeRejectsInPreviewDecryptionDrift(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "macos", "check-quicklook-scope.sh")
	goodQuickLook := writeQuickLookScopeFixture(t, true, `Quick Look remains metadata-only and does not decrypt in-preview.`)
	runOK(t, root, "bash", script, "--quicklook-dir", filepath.Join(goodQuickLook, "QuickLookExtension"), "--doc", filepath.Join(goodQuickLook, "scope.md"))

	badCode := writeQuickLookScopeFixture(t, false, `Quick Look remains metadata-only and does not decrypt in-preview.`)
	runFails(t, root, "bash", script, "--quicklook-dir", filepath.Join(badCode, "QuickLookExtension"), "--doc", filepath.Join(badCode, "scope.md"))

	badDocs := writeQuickLookScopeFixture(t, true, `Quick Look supports in-preview decryption when keys are available.`)
	runFails(t, root, "bash", script, "--quicklook-dir", filepath.Join(badDocs, "QuickLookExtension"), "--doc", filepath.Join(badDocs, "scope.md"))

	runOK(t, root, "bash", script)
}

func TestValidationDocsAndPackageGateReferenceQuickLookScopeGuard(t *testing.T) {
	root := repoRoot(t)
	validatePackage, err := os.ReadFile(filepath.Join(root, "scripts", "macos", "validate-package.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(validatePackage), "scripts/macos/check-quicklook-scope.sh") {
		t.Fatal("validate-package.sh missing Quick Look scope guard")
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/macos/check-quicklook-scope.sh",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/macos/check-quicklook-scope.sh",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/macos/check-quicklook-scope.sh",
		},
		filepath.Join("docs", "MACOS_INTEGRATION.md"): {
			"scripts/macos/check-quicklook-scope.sh",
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
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}
}

func TestCheckSensitiveStateLockRejectsUnregisteredPasswordEntries(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "macos", "check-sensitive-state-lock.sh")

	good := writeSensitiveStateLockFixture(t, true)
	runOK(t, root, "bash", script, "--ui-dir", good)

	bad := writeSensitiveStateLockFixture(t, false)
	runFails(t, root, "bash", script, "--ui-dir", bad)

	runOK(t, root, "bash", script)
}

func TestValidationDocsAndPackageGateReferenceSensitiveStateLockGuard(t *testing.T) {
	root := repoRoot(t)
	validatePackage, err := os.ReadFile(filepath.Join(root, "scripts", "macos", "validate-package.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(validatePackage), "scripts/macos/check-sensitive-state-lock.sh") {
		t.Fatal("validate-package.sh missing sensitive-state lock guard")
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/macos/check-sensitive-state-lock.sh",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/macos/check-sensitive-state-lock.sh",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/macos/check-sensitive-state-lock.sh",
		},
		filepath.Join("docs", "ARCHITECTURE.md"): {
			"scripts/macos/check-sensitive-state-lock.sh",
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
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}
}

func TestCheckStreamingFilePathsRejectsWholeFilePayloadReads(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "check-streaming-file-paths.sh")

	good := writeStreamingFilePathFixture(t, false)
	runOK(t, root, "bash", script, "--root", good)

	bad := writeStreamingFilePathFixture(t, true)
	runFails(t, root, "bash", script, "--root", bad)

	runOK(t, root, "bash", script)
}

func TestValidationDocsAndPackageGateReferenceStreamingFilePathGuard(t *testing.T) {
	root := repoRoot(t)
	validatePackage, err := os.ReadFile(filepath.Join(root, "scripts", "macos", "validate-package.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(validatePackage), "scripts/check-streaming-file-paths.sh") {
		t.Fatal("validate-package.sh missing streaming file-path guard")
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/check-streaming-file-paths.sh",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/check-streaming-file-paths.sh",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/check-streaming-file-paths.sh",
		},
		filepath.Join("docs", "ARCHITECTURE.md"): {
			"scripts/check-streaming-file-paths.sh",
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
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}
}

func TestCheckExtensionScopeConsistencyRejectsDocumentationDrift(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "macos", "check-extension-scope-consistency.sh")
	expected := []string{
		"FinderSyncExtension",
		"QuickLookExtension",
		"ThumbnailExtension",
		"ShareExtension",
	}

	goodManifest, goodDoc := writeExtensionScopeFixture(t, expected)
	runOK(t, root, "bash", script, "--manifest", goodManifest, "--doc", goodDoc)

	missingManifest, missingDoc := writeExtensionScopeFixture(t, expected[:3])
	runFails(t, root, "bash", script, "--manifest", missingManifest, "--doc", missingDoc)

	extraDocumented := append(append([]string{}, expected...), "ActionExtension")
	extraManifest, extraDoc := writeExtensionScopeFixture(t, extraDocumented)
	runFails(t, root, "bash", script, "--manifest", extraManifest, "--doc", extraDoc)

	runOK(t, root, "bash", script)
}

func TestCheckDarwinBridgeBoundariesRejectsUngatedNativeCgo(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "macos", "check-darwin-bridge-boundaries.sh")

	good := writeDarwinBridgeBoundaryFixture(t, darwinBridgeFixture{
		fileName:  "native_bridge_darwin.go",
		buildTag:  "darwin && cgo",
		defaultCI: false,
	})
	runOK(t, root, "bash", script, "--root", good)

	goodCIExcluded := writeDarwinBridgeBoundaryFixture(t, darwinBridgeFixture{
		fileName:  "native_bridge_darwin.go",
		buildTag:  "darwin && cgo && !ci",
		defaultCI: true,
	})
	runOK(t, root, "bash", script, "--root", goodCIExcluded)

	ungated := writeDarwinBridgeBoundaryFixture(t, darwinBridgeFixture{
		fileName: "native_bridge.go",
	})
	runFails(t, root, "bash", script, "--root", ungated)

	missingCIDefault := writeDarwinBridgeBoundaryFixture(t, darwinBridgeFixture{
		fileName:  "native_bridge_darwin.go",
		buildTag:  "darwin && cgo && !ci",
		defaultCI: false,
	})
	runFails(t, root, "bash", script, "--root", missingCIDefault)

	runOK(t, root, "bash", script)
}

func TestValidationDocsAndPackageGateReferenceDarwinBridgeBoundaryGuard(t *testing.T) {
	root := repoRoot(t)
	validatePackage, err := os.ReadFile(filepath.Join(root, "scripts", "macos", "validate-package.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(validatePackage), "scripts/macos/check-darwin-bridge-boundaries.sh") {
		t.Fatal("validate-package.sh missing Darwin bridge boundary guard")
	}

	prePush, err := os.ReadFile(filepath.Join(root, "scripts", "pre-push"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(prePush), "scripts/macos/check-darwin-bridge-boundaries.sh") {
		t.Fatal("scripts/pre-push missing Darwin bridge boundary guard")
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/macos/check-darwin-bridge-boundaries.sh",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/macos/check-darwin-bridge-boundaries.sh",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/macos/check-darwin-bridge-boundaries.sh",
		},
		filepath.Join("docs", "ARCHITECTURE.md"): {
			"scripts/macos/check-darwin-bridge-boundaries.sh",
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
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}
}

func TestCheckCryptoDependencyMetadataRejectsNoticeVersionDrift(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "check-crypto-dependency-metadata.sh")

	good := writeCryptoDependencyMetadataFixture(t, nil)
	runOK(t, root, "bash", script, "--root", good)

	badNotice := writeCryptoDependencyMetadataFixture(t, func(notice string) string {
		return strings.Replace(notice, "| `github.com/ProtonMail/gopenpgp/v3` | `v3.4.1` |", "| `github.com/ProtonMail/gopenpgp/v3` | `v3.4.0` |", 1)
	})
	runFails(t, root, "bash", script, "--root", badNotice)

	missingChecksum := writeCryptoDependencyMetadataFixture(t, nil)
	goSum := filepath.Join(missingChecksum, "go.sum")
	data, err := os.ReadFile(goSum)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), "github.com/cloudflare/circl v1.6.3 h1:test\n", "", 1)
	if err := os.WriteFile(goSum, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	runFails(t, root, "bash", script, "--root", missingChecksum)

	runOK(t, root, "bash", script)
}

func TestValidationDocsAndReleaseGateReferenceCryptoDependencyMetadataGuard(t *testing.T) {
	root := repoRoot(t)

	prePush, err := os.ReadFile(filepath.Join(root, "scripts", "pre-push"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(prePush), "scripts/check-crypto-dependency-metadata.sh") {
		t.Fatal("scripts/pre-push missing crypto dependency metadata guard")
	}

	makefile, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(makefile), "scripts/check-crypto-dependency-metadata.sh") {
		t.Fatal("Makefile missing crypto dependency metadata guard in release validation")
	}

	referencingDocs := map[string][]string{
		"THIRD_PARTY_NOTICES.md": {
			"Release-Critical Dependency Versions",
			"`github.com/ProtonMail/go-crypto`",
			"`github.com/ProtonMail/gopenpgp/v3`",
			"`github.com/cloudflare/circl`",
			"`golang.org/x/crypto`",
			"`golang.org/x/image`",
			"`golang.org/x/net`",
		},
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/check-crypto-dependency-metadata.sh",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/check-crypto-dependency-metadata.sh",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/check-crypto-dependency-metadata.sh",
			"THIRD_PARTY_NOTICES.md",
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
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}
}

func TestValidationDocsAndPackageGateReferenceExtensionScopeConsistencyGuard(t *testing.T) {
	root := repoRoot(t)
	validatePackage, err := os.ReadFile(filepath.Join(root, "scripts", "macos", "validate-package.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(validatePackage), "scripts/macos/check-extension-scope-consistency.sh") {
		t.Fatal("validate-package.sh missing extension scope consistency guard")
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/macos/check-extension-scope-consistency.sh",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/macos/check-extension-scope-consistency.sh",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/macos/check-extension-scope-consistency.sh",
		},
		filepath.Join("docs", "MACOS_INTEGRATION.md"): {
			"## Shipped Extensions",
			"scripts/macos/check-extension-scope-consistency.sh",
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

func TestManualTestingGuideCheckerValidatesGuideAndFixtures(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "check-manual-testing-guide.sh")
	guide := filepath.Join(root, "docs", "MANUAL_TESTING_GUIDE.md")

	runOK(t, root, "bash", script, guide)

	prechecked := writeManualGuideFixture(t, guide, func(text string) string {
		return strings.Replace(text, "- [ ] QA lead reviewed", "- [x] QA lead reviewed", 1)
	})
	runFails(t, root, "bash", script, prechecked)

	missingGate := writeManualGuideFixture(t, guide, func(text string) string {
		return strings.Replace(text, "### EXT-SHARE-1.3: Share Failure States", "### EXT-SHARE-9.9: Share Failure States", 1)
	})
	runFails(t, root, "bash", script, missingGate)
}

func TestValidationDocsAndReleaseTargetReferenceManualTestingGuideChecker(t *testing.T) {
	root := repoRoot(t)
	makefile, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(makefile), "scripts/check-manual-testing-guide.sh") {
		t.Fatal("Makefile missing manual testing guide checker in release validation")
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/check-manual-testing-guide.sh",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/check-manual-testing-guide.sh",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/check-manual-testing-guide.sh",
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
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}
}

func TestPrePushScriptRunsQualityGateAndDocumentsOptions(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "pre-push")
	data, err := os.ReadFile(script)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"PGP_CLIENT_GO_PRE_PUSH_SKIP_GO_TOOLS",
		"PGP_CLIENT_GO_PRE_PUSH_SKIP_GUARDRAILS",
		"PGP_CLIENT_GO_PRE_PUSH_SKIP_SCREENSHOTS",
		"PGP_CLIENT_GO_PRE_PUSH_RUN_TESTS",
		"PGP_CLIENT_GO_PRE_PUSH_RUN_PACKAGE",
		"gofmt -l",
		"go vet -tags ci ./...",
		"scripts/check-hardcoded-ui-strings.sh",
		"scripts/check-screenshots.sh app-store-assets/screenshots",
		"scripts/macos/check-release-entitlements.sh --source",
		"scripts/macos/check-quicklook-scope.sh",
		"scripts/macos/check-sensitive-state-lock.sh",
		"scripts/check-streaming-file-paths.sh",
		"scripts/macos/check-darwin-bridge-boundaries.sh",
		"scripts/macos/check-extension-scope-consistency.sh",
		"scripts/check-manual-testing-guide.sh",
		"make validate-macos",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("scripts/pre-push missing %q", want)
		}
	}

	cmd := exec.Command("bash", script)
	cmd.Dir = root
	cmd.Env = append(
		os.Environ(),
		"PGP_CLIENT_GO_PRE_PUSH_SKIP_GO_TOOLS=1",
		"PGP_CLIENT_GO_PRE_PUSH_SKIP_GUARDRAILS=1",
		"PGP_CLIENT_GO_PRE_PUSH_SKIP_SCREENSHOTS=1",
		"PGP_CLIENT_GO_PRE_PUSH_RUN_TESTS=0",
		"PGP_CLIENT_GO_PRE_PUSH_RUN_PACKAGE=0",
	)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("skipped pre-push run failed: %v\n%s", err, output)
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/pre-push",
			"PGP_CLIENT_GO_PRE_PUSH_RUN_TESTS",
			"PGP_CLIENT_GO_PRE_PUSH_RUN_PACKAGE",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/pre-push",
			"PGP_CLIENT_GO_PRE_PUSH_RUN_TESTS",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/pre-push",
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
				t.Fatalf("%s missing %q", relative, want)
			}
		}
	}
}

func TestLocalizationParityScriptRunsCatalogGateAndIsWired(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, "scripts", "check-localization-parity.sh")
	data, err := os.ReadFile(script)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{
		"go test -count=1 -tags ci ./internal/ui",
		"TestLocalizeUsesConfiguredCatalogsAndFallsBackToEnglish",
		"TestLocalizationCatalogsHaveMatchingKeys",
		"TestNonEnglishOverrideCatalogsAvoidEnglishFallbacks",
		"TestNonEnglish.*UsesLocalizedCatalogs",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("scripts/check-localization-parity.sh missing %q", want)
		}
	}
	runOK(t, root, "bash", script)

	prePush, err := os.ReadFile(filepath.Join(root, "scripts", "pre-push"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(prePush), "scripts/check-localization-parity.sh") {
		t.Fatal("scripts/pre-push missing localization parity guard")
	}

	referencingDocs := map[string][]string{
		filepath.Join("docs", "VALIDATION.md"): {
			"scripts/check-localization-parity.sh",
		},
		filepath.Join("docs", "RELEASE_TEST_MATRIX.md"): {
			"scripts/check-localization-parity.sh",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"scripts/check-localization-parity.sh",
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
				t.Fatalf("%s missing %q", relative, want)
			}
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
			"scripts/record-screenshot-provenance.sh",
			"scripts/check-screenshots.sh",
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

func TestAppStoreScreenshotToolingValidatesManifestAndProvenance(t *testing.T) {
	root := repoRoot(t)
	manifestPath := filepath.Join(root, "app-store-assets", "screenshots", "manifest.json")
	readmePath := filepath.Join(root, "app-store-assets", "screenshots", "README.md")
	checkScript := filepath.Join(root, "scripts", "check-screenshots.sh")
	provenanceScript := filepath.Join(root, "scripts", "record-screenshot-provenance.sh")

	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	readmeBytes, err := os.ReadFile(readmePath)
	if err != nil {
		t.Fatal(err)
	}
	manifest := string(manifestBytes)
	readme := string(readmeBytes)
	for _, want := range []string{
		"PGP Client Go",
		"2880x1800",
		"TBD-at-capture",
		"01-key-list-light.png",
		"07-settings-dark.png",
		"08-finder-share-integration-dark.png",
		"scripts/record-screenshot-provenance.sh",
		"scripts/check-screenshots.sh",
	} {
		if !strings.Contains(manifest+readme, want) {
			t.Fatalf("screenshot manifest/readme missing %q", want)
		}
	}

	runOK(t, root, "bash", checkScript, filepath.Join(root, "app-store-assets", "screenshots"))
	runFails(t, root, "bash", checkScript, filepath.Join(root, "app-store-assets", "screenshots"), "--require-complete")

	tempDir := t.TempDir()
	good := filepath.Join(tempDir, "good")
	writeScreenshotManifest(t, good, "8x8", "1.0.0")
	writePNG(t, filepath.Join(good, "light", "01-key-list-light.png"), 8, 8)
	writePNG(t, filepath.Join(good, "dark", "01-key-list-dark.png"), 8, 8)
	runOK(t, root, "bash", checkScript, good, "--require-complete")

	badDim := filepath.Join(tempDir, "bad-dim")
	writeScreenshotManifest(t, badDim, "8x8", "1.0.0")
	writePNG(t, filepath.Join(badDim, "light", "01-key-list-light.png"), 9, 8)
	writePNG(t, filepath.Join(badDim, "dark", "01-key-list-dark.png"), 8, 8)
	runFails(t, root, "bash", checkScript, badDim)

	provenance := filepath.Join(tempDir, "provenance", "manifest.json")
	writeScreenshotManifest(t, filepath.Dir(provenance), "8x8", "TBD-at-capture")
	runOK(t, root, "bash", provenanceScript, provenance, "", "archive-1", "2x (Retina)", "QA Reviewer")
	updatedBytes, err := os.ReadFile(provenance)
	if err != nil {
		t.Fatal(err)
	}
	updated := string(updatedBytes)
	for _, want := range []string{
		"archive-1",
		"2x (Retina)",
		"QA Reviewer",
	} {
		if !strings.Contains(updated, want) {
			t.Fatalf("recorded provenance missing %q in:\n%s", want, updated)
		}
	}
}

func TestPrivacyPolicyArtifactsCoverSourceBackedDataFlows(t *testing.T) {
	root := repoRoot(t)
	requiredFiles := map[string][]string{
		filepath.Join("docs", "DATA_FLOW_AUDIT.md"): {
			"PGP Client Go Data Flow Audit",
			"~/Library/Application Support/pgp-client-go",
			"group.com.thalesmms.pgpclientgo.shared",
			"PGP_CLIENT_GO_APP_GROUP_CONTAINER",
			"go-keyring",
			"Keyserver requests are user-initiated",
			"secret keys",
			"passphrases",
			"PrivacyInfo.xcprivacy",
			"internal/pgp/keyserver.go",
		},
		filepath.Join("docs", "APP_PRIVACY_DISCLOSURE.md"): {
			"PGP Client Go App Privacy Disclosure",
			"Do not rely on a blanket `No, we do not collect data from this app.` answer",
			"DATA_FLOW_AUDIT.md",
			"website/privacy.html",
			"keyserver",
			"Privacy Manifest Coverage",
			"Remaining privacy blocker",
		},
		filepath.Join("docs", "PRIVACY_POLICY_VERIFICATION.md"): {
			"PGP Client Go Privacy Policy Verification",
			"website/privacy.html",
			"DATA_FLOW_AUDIT.md",
			"Overall status: `Verified`",
			"No analytics / tracking",
			"Local storage paths",
			"Keyserver network access",
			"Notification behavior",
		},
		filepath.Join("website", "privacy.html"): {
			"PGP Client Go Privacy Policy",
			"No analytics or tracking",
			"Local storage",
			"~/Library/Application Support/pgp-client-go",
			"group.com.thalesmms.pgpclientgo.shared",
			"Keyserver network access",
			"Secret keys and passphrases are not uploaded",
		},
	}
	for relative, wants := range requiredFiles {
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
			"website/privacy.html",
			"docs/DATA_FLOW_AUDIT.md",
			"docs/PRIVACY_POLICY_VERIFICATION.md",
		},
		filepath.Join("docs", "PRIVACY_COMPLIANCE.md"): {
			"docs/DATA_FLOW_AUDIT.md",
			"docs/APP_PRIVACY_DISCLOSURE.md",
			"docs/PRIVACY_POLICY_VERIFICATION.md",
		},
		filepath.Join("docs", "FEATURE_MATRIX.md"): {
			"docs/DATA_FLOW_AUDIT.md",
			"docs/APP_PRIVACY_DISCLOSURE.md",
			"docs/PRIVACY_POLICY_VERIFICATION.md",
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

func fakePackagedReleaseApp(t *testing.T) string {
	t.Helper()
	app := fakeAppBundle(t)
	if err := os.MkdirAll(filepath.Join(app, "Contents", "Resources"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, "Contents", "Info.plist"), []byte("<plist/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, "Contents", "Resources", "PrivacyInfo.xcprivacy"), []byte("<plist/>"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"FinderSyncExtension", "QuickLookExtension", "ThumbnailExtension", "ShareExtension"} {
		bundle := filepath.Join(app, "Contents", "PlugIns", target+".appex")
		resources := filepath.Join(bundle, "Contents", "Resources")
		if err := os.MkdirAll(resources, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(bundle, "Contents", "Info.plist"), []byte("<plist/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(resources, "PrivacyInfo.xcprivacy"), []byte("<plist/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, language := range []string{"en", "pt", "de", "es", "fr", "zh-Hans"} {
			localized := filepath.Join(resources, language+".lproj")
			if err := os.MkdirAll(localized, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(localized, "Localizable.strings"), []byte("\"OK\" = \"OK\";\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return app
}

func canonicalReleaseEntitlements() map[string][]string {
	return map[string][]string{
		"PGPClient": {
			"com.apple.security.app-sandbox",
			"com.apple.security.application-groups",
			"com.apple.security.files.user-selected.read-write",
			"com.apple.security.network.client",
		},
		"FinderSyncExtension": {
			"com.apple.security.app-sandbox",
			"com.apple.security.application-groups",
		},
		"QuickLookExtension": {
			"com.apple.security.app-sandbox",
			"com.apple.security.application-groups",
		},
		"ThumbnailExtension": {
			"com.apple.security.app-sandbox",
		},
		"ShareExtension": {
			"com.apple.security.app-sandbox",
			"com.apple.security.application-groups",
			"com.apple.security.files.user-selected.read-write",
		},
	}
}

func writeEntitlementFixtureSet(t *testing.T, dir string, specs map[string][]string, appGroup string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	names := []string{"PGPClient", "FinderSyncExtension", "QuickLookExtension", "ThumbnailExtension", "ShareExtension", "RogueExtension"}
	for _, name := range names {
		keys, ok := specs[name]
		if !ok {
			continue
		}
		writeEntitlementPlist(t, filepath.Join(dir, name+".plist"), keys, appGroup)
	}
}

func writeEntitlementPlist(t *testing.T, path string, keys []string, appGroup string) {
	t.Helper()
	var builder strings.Builder
	builder.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
`)
	for _, key := range keys {
		builder.WriteString("\t<key>" + key + "</key>\n")
		if key == "com.apple.security.application-groups" {
			builder.WriteString("\t<array>\n\t\t<string>" + appGroup + "</string>\n\t</array>\n")
		} else {
			builder.WriteString("\t<true/>\n")
		}
	}
	builder.WriteString(`</dict>
</plist>
`)
	if err := os.WriteFile(path, []byte(builder.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeQuickLookScopeFixture(t *testing.T, metadataOnly bool, docText string) string {
	t.Helper()
	root := t.TempDir()
	quickLook := filepath.Join(root, "QuickLookExtension")
	resources := filepath.Join(quickLook, "Resources", "en.lproj")
	if err := os.MkdirAll(resources, 0o755); err != nil {
		t.Fatal(err)
	}
	source := `import Cocoa

final class PreviewViewController {
    func render() {
        Text("quicklook_open_in_app_to_decrypt")
    }
}
`
	if !metadataOnly {
		source = `import Cocoa

final class PreviewViewController {
    var showPassphrasePrompt = false
    func render() {
        Button("Decrypt Preview") { showPassphrasePrompt = true }
    }
}
`
	}
	if err := os.WriteFile(filepath.Join(quickLook, "PreviewViewController.swift"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	stringsFile := `"quicklook_open_in_app_to_decrypt" = "To decrypt this file, open it in PGP Client.";
`
	if err := os.WriteFile(filepath.Join(resources, "Localizable.strings"), []byte(stringsFile), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "scope.md"), []byte(docText+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func writeSensitiveStateLockFixture(t *testing.T, registered bool) string {
	t.Helper()
	uiDir := filepath.Join(t.TempDir(), "internal", "ui")
	if err := os.MkdirAll(uiDir, 0o755); err != nil {
		t.Fatal(err)
	}
	app := `package ui

import "fyne.io/fyne/v2/widget"

type Desktop struct{}

func (d *Desktop) newSensitivePasswordEntry() *widget.Entry {
	entry := widget.NewPasswordEntry()
	d.registerSensitiveEntry(entry)
	return entry
}

func (d *Desktop) registerSensitiveEntry(entry *widget.Entry) {}
`
	if err := os.WriteFile(filepath.Join(uiDir, "app.go"), []byte(app), 0o644); err != nil {
		t.Fatal(err)
	}
	operation := `package ui

import "fyne.io/fyne/v2/widget"

func (d *Desktop) buildPasswordField() *widget.Entry {
	return d.newSensitivePasswordEntry()
}
`
	if !registered {
		operation = `package ui

import "fyne.io/fyne/v2/widget"

func (d *Desktop) buildPasswordField() *widget.Entry {
	return widget.NewPasswordEntry()
}
`
	}
	if err := os.WriteFile(filepath.Join(uiDir, "operations.go"), []byte(operation), 0o644); err != nil {
		t.Fatal(err)
	}
	return uiDir
}

func writeManualGuideFixture(t *testing.T, source string, mutate func(string) string) string {
	t.Helper()
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "MANUAL_TESTING_GUIDE.md")
	text := string(data)
	if mutate != nil {
		text = mutate(text)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func writeStreamingFilePathFixture(t *testing.T, wholeFileRead bool) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "internal", "pgp"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "internal", "ui"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "cmd", "pgp-client-cli"), 0o755); err != nil {
		t.Fatal(err)
	}

	fileOps := `package pgp

func (s *Service) EncryptFile(ctx context.Context, inputPath, outputPath string, req model.EncryptRequest) error {
	input, err := os.Open(inputPath)
	return atomicOutput(outputPath, 0o600, func(output *os.File) error {
		writer, err := handle.EncryptingWriter(output, gcrypto.Bytes)
		_, err = copyWithContext(ctx, writer, input)
		return err
	})
}

func EncryptFileWithPublicKeyBundle(ctx context.Context, inputPath, outputPath string, publicKeyBundle []byte, req model.EncryptRequest) error {
	input, err := os.Open(inputPath)
	return atomicOutput(outputPath, 0o600, func(output *os.File) error {
		writer, err := handle.EncryptingWriter(output, gcrypto.Bytes)
		_, err = copyWithContext(ctx, writer, input)
		return err
	})
}

func (s *Service) DecryptFile(ctx context.Context, inputPath, outputPath string, req model.DecryptRequest) (model.DecryptResult, error) {
	input, err := os.Open(inputPath)
	err = atomicOutput(outputPath, 0o600, func(output *os.File) error {
		reader, err := handle.DecryptingReader(input, gcrypto.Auto)
		_, err = copyWithContext(ctx, output, reader)
		return err
	})
	return result, err
}

func inspectEncryptionFile(path string) (encryptionEnvelope, error) {
	file, err := os.Open(path)
	header := make([]byte, 128)
	n, err := file.Read(header)
	_ = n
	return inspectEncryptionPackets(file)
}

func (s *Service) SignFile(ctx context.Context, inputPath, outputPath string, req model.SignRequest) error {
	input, err := os.Open(inputPath)
	return atomicOutput(outputPath, 0o644, func(output *os.File) error {
		writer, err := clearsign.Encode(output, signingKey.PrivateKey, nil)
		_, err = copyWithContext(ctx, writer, input)
		writer, err = handle.SigningWriter(output, gcrypto.Bytes)
		_, err = copyWithContext(ctx, writer, input)
		return err
	})
}

func (s *Service) VerifyFile(ctx context.Context, dataPath, signaturePath, outputPath string, req model.VerifyRequest) (model.VerifyResult, error) {
	signature, err := os.Open(signaturePath)
	dataFile, err := os.Open(dataPath)
	reader, err := handle.VerifyingReader(dataFile, signature, gcrypto.Auto)
	pending, err := fileutil.NewPending(outputPath, 0o644, 0o755)
	_, err = copyWithContext(ctx, pending.File, reader)
	return result, err
}

func (s *Service) verifyCleartextFile(ctx context.Context, signaturePath, outputPath string) (model.VerifyResult, error) {
	input, err := os.Open(signaturePath)
	err = streamCleartextSignedMessage(ctx, input, signed, plaintext, &armoredSignature)
	reader, err := handle.VerifyingReader(signed, bytes.NewReader(armoredSignature.Bytes()), gcrypto.Auto)
	_, err = copyWithContext(ctx, io.Discard, reader)
	return result, err
}

func copyWithContext(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	buffer := make([]byte, 128*1024)
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	default:
	}
	n, err := src.Read(buffer)
	if n > 0 {
		_, err = dst.Write(buffer[:n])
	}
	return int64(n), err
}
`
	if wholeFileRead {
		fileOps = strings.Replace(fileOps, "input, err := os.Open(inputPath)", "input, err := os.Open(inputPath)\n\tpayload, err := os.ReadFile(inputPath)\n\t_ = payload", 1)
	}
	if err := os.WriteFile(filepath.Join(root, "internal", "pgp", "file_ops.go"), []byte(fileOps), 0o644); err != nil {
		t.Fatal(err)
	}

	app := `package ui

func (d *Desktop) openPath(path string) {
	prefix, _ := readPrefix(path, 16*1024)
	_ = prefix
}

func readPrefix(path string, limit int64) ([]byte, error) {
	file, err := os.Open(path)
	return io.ReadAll(io.LimitReader(file, limit))
}
`
	if err := os.WriteFile(filepath.Join(root, "internal", "ui", "app.go"), []byte(app), 0o644); err != nil {
		t.Fatal(err)
	}

	cli := `package main

func shareEncryptFile(args []string) error {
	keyBundle, err := os.ReadFile(*keysPath)
	return pgpcore.EncryptFileWithPublicKeyBundle(context.Background(), fs.Arg(0), fs.Arg(1), keyBundle, model.EncryptRequest{})
}
`
	if err := os.WriteFile(filepath.Join(root, "cmd", "pgp-client-cli", "main.go"), []byte(cli), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

type darwinBridgeFixture struct {
	fileName  string
	buildTag  string
	defaultCI bool
}

func writeDarwinBridgeBoundaryFixture(t *testing.T, fixture darwinBridgeFixture) string {
	t.Helper()
	root := t.TempDir()
	uiDir := filepath.Join(root, "internal", "ui")
	if err := os.MkdirAll(uiDir, 0o755); err != nil {
		t.Fatal(err)
	}

	var source strings.Builder
	if fixture.buildTag != "" {
		source.WriteString("//go:build " + fixture.buildTag + "\n\n")
	}
	source.WriteString(`package ui

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation

#import <Foundation/Foundation.h>
*/
import "C"

func nativeBridgeProbe() {
	_ = C.int(0)
}
`)
	if err := os.WriteFile(filepath.Join(uiDir, fixture.fileName), []byte(source.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	defaultTag := "!darwin || !cgo"
	if fixture.defaultCI {
		defaultTag += " || ci"
	}
	defaultSource := "//go:build " + defaultTag + "\n\npackage ui\n"
	if err := os.WriteFile(filepath.Join(uiDir, "native_bridge_default.go"), []byte(defaultSource), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func writeCryptoDependencyMetadataFixture(t *testing.T, mutateNotice func(string) string) string {
	t.Helper()
	root := t.TempDir()

	goMod := `module example.test/pgp-client

go 1.25.0

require (
	fyne.io/fyne/v2 v2.7.4
	github.com/ProtonMail/go-crypto v1.4.1
	github.com/ProtonMail/gopenpgp/v3 v3.4.1
	github.com/cloudflare/circl v1.6.3 // indirect
	github.com/zalando/go-keyring v0.2.8
		golang.org/x/crypto v0.51.0
		golang.org/x/image v0.41.0
		golang.org/x/net v0.55.0
)
`
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}

	goSum := `fyne.io/fyne/v2 v2.7.4 h1:test
github.com/ProtonMail/go-crypto v1.4.1 h1:test
github.com/ProtonMail/gopenpgp/v3 v3.4.1 h1:test
github.com/cloudflare/circl v1.6.3 h1:test
github.com/zalando/go-keyring v0.2.8 h1:test
golang.org/x/crypto v0.51.0 h1:test
golang.org/x/image v0.41.0 h1:test
golang.org/x/net v0.55.0 h1:test
`
	if err := os.WriteFile(filepath.Join(root, "go.sum"), []byte(goSum), 0o644); err != nil {
		t.Fatal(err)
	}

	notice := `# Third-Party Notices

## Release-Critical Dependency Versions

| Module | Version | License | Release use |
| --- | --- | --- | --- |
| ` + "`fyne.io/fyne/v2`" + ` | ` + "`v2.7.4`" + ` | BSD 3-Clause License | Desktop GUI toolkit |
| ` + "`github.com/ProtonMail/go-crypto`" + ` | ` + "`v1.4.1`" + ` | BSD 3-Clause License | OpenPGP packet handling |
| ` + "`github.com/ProtonMail/gopenpgp/v3`" + ` | ` + "`v3.4.1`" + ` | MIT License | High-level OpenPGP operations |
| ` + "`github.com/cloudflare/circl`" + ` | ` + "`v1.6.3`" + ` | BSD 3-Clause License | X25519/ECC support |
| ` + "`github.com/zalando/go-keyring`" + ` | ` + "`v0.2.8`" + ` | MIT License | Platform credential vault integration |
| ` + "`golang.org/x/crypto`" + ` | ` + "`v0.51.0`" + ` | BSD 3-Clause License | Argon2id and PBKDF2 |
| ` + "`golang.org/x/image`" + ` | ` + "`v0.41.0`" + ` | BSD 3-Clause License | Image decoding and rendering support |
| ` + "`golang.org/x/net`" + ` | ` + "`v0.55.0`" + ` | BSD 3-Clause License | Networking support |
`
	if mutateNotice != nil {
		notice = mutateNotice(notice)
	}
	if err := os.WriteFile(filepath.Join(root, "THIRD_PARTY_NOTICES.md"), []byte(notice), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func writeExtensionScopeFixture(t *testing.T, documented []string) (string, string) {
	t.Helper()
	root := t.TempDir()
	scriptDir := filepath.Join(root, "scripts", "macos")
	docsDir := filepath.Join(root, "docs")
	if err := os.MkdirAll(scriptDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(docsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	manifestPath := filepath.Join(scriptDir, "entitlements-manifest.json")
	manifest := `{
  "targets": [
    {"name": "PGPClient", "kind": "app"},
    {"name": "FinderSyncExtension", "kind": "extension"},
    {"name": "QuickLookExtension", "kind": "extension"},
    {"name": "ThumbnailExtension", "kind": "extension"},
    {"name": "ShareExtension", "kind": "extension"}
  ]
}
`
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}

	docPath := filepath.Join(docsDir, "MACOS_INTEGRATION.md")
	var doc strings.Builder
	doc.WriteString("# macOS Integration\n\n## Shipped Extensions\n\n")
	for _, name := range documented {
		doc.WriteString("- `" + name + "`\n")
	}
	doc.WriteString("\n## Runtime Notes\n\nThe next section must not be parsed as shipped scope.\n")
	if err := os.WriteFile(docPath, []byte(doc.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	return manifestPath, docPath
}

func writeFakeTool(t *testing.T, dir, name, script string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeScreenshotManifest(t *testing.T, dir, dimensions, provenance string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "light"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "dark"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{
  "schemaVersion": 1,
  "description": "Test screenshot manifest",
  "target": {
    "requiredDimensions": "` + dimensions + `",
    "fileType": "png",
    "appearances": ["light", "dark"],
    "namingConvention": "{sequence:02d}-{subject}-{appearance}.png"
  },
  "build": {
    "appVersion": "` + provenance + `",
    "buildNumber": "` + provenance + `",
    "gitCommit": "` + provenance + `",
    "archiveIdentifier": "` + provenance + `",
    "macOSVersion": "` + provenance + `",
    "hardwareModel": "` + provenance + `",
    "displayScale": "` + provenance + `",
    "capturedAt": "` + provenance + `",
    "capturedBy": "` + provenance + `"
  },
  "screenshots": [
    {
      "sequence": 1,
      "subject": "key-list",
      "optional": false,
      "featureClaim": "Keyring list of imported and generated OpenPGP keys",
      "files": {
        "light": "light/01-key-list-light.png",
        "dark": "dark/01-key-list-dark.png"
      }
    }
  ]
}
`
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writePNG(t *testing.T, path string, width, height int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff})
		}
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, img); err != nil {
		t.Fatal(err)
	}
}

func runOK(t *testing.T, dir string, command string, args ...string) {
	t.Helper()
	cmd := exec.Command(command, args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %s failed: %v\n%s", command, strings.Join(args, " "), err, output)
	}
}

func runFails(t *testing.T, dir string, command string, args ...string) {
	t.Helper()
	cmd := exec.Command(command, args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("%s %s succeeded unexpectedly:\n%s", command, strings.Join(args, " "), output)
	}
}
