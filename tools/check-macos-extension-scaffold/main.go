package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	appGroupIdentifier = "group.com.thalesmms.pgpclientgo.shared"
	encryptedTypeID    = "com.thalesmms.pgpclientgo.pgp-encrypted"
	armoredTypeID      = "com.thalesmms.pgpclientgo.pgp-armored"
)

type extensionContract struct {
	name           string
	extensionPath  string
	displayName    string
	pointID        string
	principalClass string
	supportedTypes []string
	searchable     *bool
	shareMaxFiles  *int
	appGroup       bool
	readWrite      bool
	localizedKeys  []string
}

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	if err := run(root); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(root string) error {
	for _, contract := range extensionContracts() {
		if err := checkExtension(root, contract); err != nil {
			return err
		}
	}
	return nil
}

func extensionContracts() []extensionContract {
	searchable := true
	shareMaxFiles := 10
	return []extensionContract{
		{
			name:           "Finder Sync",
			extensionPath:  "FinderSyncExtension",
			displayName:    "FinderSyncExtension",
			pointID:        "com.apple.FinderSync",
			principalClass: "$(PRODUCT_MODULE_NAME).FinderSync",
			appGroup:       true,
			localizedKeys: []string{
				"findersync.badge_encrypted",
				"findersync.decrypt_with_app",
				"findersync.encrypt_with_app",
			},
		},
		{
			name:           "Quick Look",
			extensionPath:  "QuickLookExtension",
			displayName:    "QuickLookExtension",
			pointID:        "com.apple.quicklook.preview",
			principalClass: "$(PRODUCT_MODULE_NAME).PreviewViewController",
			supportedTypes: []string{encryptedTypeID, armoredTypeID},
			searchable:     &searchable,
			appGroup:       true,
			localizedKeys: []string{
				"quicklook_encryption_pgp_encrypted_file",
				"quicklook_format_ascii_armored",
				"quicklook_format_binary",
				"quicklook_format_openpgp",
				"quicklook_pgp_file",
			},
		},
		{
			name:           "Thumbnail",
			extensionPath:  "ThumbnailExtension",
			displayName:    "ThumbnailExtension",
			pointID:        "com.apple.quicklook.thumbnail",
			principalClass: "$(PRODUCT_MODULE_NAME).ThumbnailProvider",
			supportedTypes: []string{encryptedTypeID, armoredTypeID},
			localizedKeys:  []string{"thumbnail.encrypted_accessibility"},
		},
		{
			name:           "Share",
			extensionPath:  "ShareExtension",
			displayName:    "Encrypt with PGP Client",
			pointID:        "com.apple.share-services",
			principalClass: "$(PRODUCT_MODULE_NAME).ShareViewController",
			shareMaxFiles:  &shareMaxFiles,
			appGroup:       true,
			readWrite:      true,
			localizedKeys: []string{
				"shareext.cancel",
				"shareext.encrypt",
				"shareext.encrypt_files",
				"shareext.files_to_encrypt",
				"shareext.loading_files",
				"shareext.no_keys_available",
				"shareext.no_supported_files",
				"shareext.openpgp_recipient",
				"shareext.open_app_to_refresh_keys",
				"shareext.recipients",
				"shareext.search_recipients",
				"shareext.select_recipients",
				"shareext.selected_count",
				"shareext.encrypting_files",
				"shareext.encryption_failed",
				"shareext.helper_unavailable",
				"shareext.unable_to_open_app",
			},
		},
	}
}

func checkExtension(root string, contract extensionContract) error {
	base := filepath.Join(root, "macos", "extensions", contract.extensionPath)
	info, err := parsePlist(filepath.Join(base, "Info.plist"))
	if err != nil {
		return fmt.Errorf("%s Info.plist: %w", contract.name, err)
	}
	if err := checkInfoPlist(info, contract); err != nil {
		return fmt.Errorf("%s Info.plist: %w", contract.name, err)
	}
	entitlements, err := parsePlist(filepath.Join(base, contract.extensionPath+".entitlements"))
	if err != nil {
		return fmt.Errorf("%s entitlements: %w", contract.name, err)
	}
	if err := checkEntitlements(entitlements, contract); err != nil {
		return fmt.Errorf("%s entitlements: %w", contract.name, err)
	}
	if _, err := os.Stat(filepath.Join(base, "PrivacyInfo.xcprivacy")); err != nil {
		return fmt.Errorf("%s privacy manifest: %w", contract.name, err)
	}
	if err := checkLocalizedResources(base, contract); err != nil {
		return fmt.Errorf("%s localized resources: %w", contract.name, err)
	}
	if err := checkSourceContract(base, contract); err != nil {
		return fmt.Errorf("%s source contract: %w", contract.name, err)
	}
	return nil
}

func checkSourceContract(base string, contract extensionContract) error {
	switch contract.extensionPath {
	case "FinderSyncExtension":
		return checkFinderSyncErrorForwardingSource(filepath.Join(base, "FinderSync.swift"))
	case "QuickLookExtension":
		return checkQuickLookMetadataPreviewSource(filepath.Join(base, "PreviewViewController.swift"))
	case "ThumbnailExtension":
		return checkThumbnailEncryptedOnlySource(filepath.Join(base, "ThumbnailProvider.swift"))
	case "ShareExtension":
		return checkShareExtensionUISource(filepath.Join(base, "ShareViewController.swift"))
	default:
		return nil
	}
}

func checkFinderSyncErrorForwardingSource(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	source := string(content)
	for _, want := range []string{
		"resolveMainAppURL",
		"Bundle.main.bundleURL",
		"SharedConfiguration.finderSyncErrorsKey",
		"FinderSyncErrorQueue.enqueue",
		"decryptSelectedItems",
		"selected.filter",
		"PGPFileAnalyzer.isEncryptedFile",
		"NSWorkspace.OpenConfiguration",
		"NSWorkspace.shared.open(",
		"withApplicationAt:",
		"error.localizedDescription",
		"forwardErrorToContainingApp",
	} {
		if !strings.Contains(source, want) {
			return fmt.Errorf("%s missing %q", path, want)
		}
	}
	return nil
}

func checkQuickLookMetadataPreviewSource(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	source := string(content)
	for _, want := range []string{
		"quicklook_encryption_information_section",
		"quicklook_file_information_section",
		"quicklook_recipients_section",
		"quicklook_open_in_app_to_decrypt",
		"quicklook_format_ascii_armored",
		"quicklook_format_binary",
		"quicklook_format_openpgp",
		"recipientKeyIDs",
		"PGPFileAnalyzer.metadata",
		"recipientRows",
		"ByteCountFormatter",
		"resourceValues",
	} {
		if !strings.Contains(source, want) {
			return fmt.Errorf("%s missing %q", path, want)
		}
	}
	return nil
}

func checkThumbnailEncryptedOnlySource(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	source := string(content)
	for _, want := range []string{
		"PGPFileAnalyzer.isEncryptedFile(request.fileURL)",
		"handler(nil, nil)",
		"thumbnail.encrypted_accessibility",
		"QLThumbnailReply(contextSize:",
	} {
		if !strings.Contains(source, want) {
			return fmt.Errorf("%s missing %q", path, want)
		}
	}
	return nil
}

func checkShareExtensionUISource(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	source := string(content)
	for _, want := range []string{
		"containerURL(forSecurityApplicationGroupIdentifier:",
		"SharedConfiguration.sharedKeysFileName",
		"shareext.files_to_encrypt",
		"shareext.loading_files",
		"shareext.no_keys_available",
		"shareext.no_supported_files",
		"shareext.open_app_to_refresh_keys",
		"shareext.recipients",
		"shareext.search_recipients",
		"shareext.selected_count",
		"shareext.encrypting_files",
		"shareext.encryption_failed",
		"shareext.helper_unavailable",
		"shareext.unable_to_open_app",
		"shareext.openpgp_recipient",
		"errorMessage",
		"isEncrypting",
		"isLoadingFiles",
		"errorView",
		"emptyRecipientsView",
		"NSSearchField",
		"NSStackView",
		"NSButton",
		"loadSharedRecipients",
		"filteredRecipients",
		"searchRecipients",
		"sendsSearchStringImmediately",
		"extractSharedFiles",
		"extractSharedFiles(completion:",
		"DispatchGroup",
		"group.notify",
		"UTType.fileURL.identifier",
		"loadFileRepresentation",
		"loadDataRepresentation",
		"registeredTypeIdentifiers",
		"suggestedName",
		"FileManager.default.temporaryDirectory",
		"isExcludedFromBackup",
		"completionHandler:",
		"showError",
		"shareEncryptHelperURL",
		"runShareEncryptHelper",
		"SharedConfiguration.shareHelperExecutableName",
		"Process()",
		"share-encrypt",
		"encryptedOutputURL",
		"openSharedFilesInContainingApp",
	} {
		if !strings.Contains(source, want) {
			return fmt.Errorf("%s missing %q", path, want)
		}
	}
	for _, forbidden := range []string{
		"DispatchSemaphore",
		".wait(",
	} {
		if strings.Contains(source, forbidden) {
			return fmt.Errorf("%s contains blocking loader pattern %q", path, forbidden)
		}
	}
	return nil
}

func checkLocalizedResources(base string, contract extensionContract) error {
	for _, language := range extensionLocales() {
		path := filepath.Join(base, "Resources", language+".lproj", "Localizable.strings")
		keys, err := parseStringsKeys(path)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		for _, key := range contract.localizedKeys {
			if !keys[key] {
				return fmt.Errorf("%s missing key %q", path, key)
			}
		}
	}
	return nil
}

func extensionLocales() []string {
	return []string{"en", "pt", "de", "es", "fr", "zh-Hans"}
}

func parseStringsKeys(path string) (map[string]bool, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	keys := map[string]bool{}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "\"") {
			continue
		}
		rest := strings.TrimPrefix(line, "\"")
		key, _, ok := strings.Cut(rest, "\"")
		if ok && key != "" {
			keys[key] = true
		}
	}
	return keys, nil
}

func checkInfoPlist(info map[string]any, contract extensionContract) error {
	if got := stringValue(info["CFBundleDisplayName"]); got != contract.displayName {
		return fmt.Errorf("CFBundleDisplayName = %q, want %q", got, contract.displayName)
	}
	extension, ok := info["NSExtension"].(map[string]any)
	if !ok {
		return errors.New("missing NSExtension dictionary")
	}
	if got := stringValue(extension["NSExtensionPointIdentifier"]); got != contract.pointID {
		return fmt.Errorf("NSExtensionPointIdentifier = %q, want %q", got, contract.pointID)
	}
	if got := stringValue(extension["NSExtensionPrincipalClass"]); got != contract.principalClass {
		return fmt.Errorf("NSExtensionPrincipalClass = %q, want %q", got, contract.principalClass)
	}
	attributes, _ := extension["NSExtensionAttributes"].(map[string]any)
	if len(contract.supportedTypes) > 0 {
		got := stringSlice(attributes["QLSupportedContentTypes"])
		if !sameStrings(got, contract.supportedTypes) {
			return fmt.Errorf("QLSupportedContentTypes = %v, want %v", got, contract.supportedTypes)
		}
	}
	if contract.searchable != nil {
		if got := boolValue(attributes["QLSupportsSearchableItems"]); got != *contract.searchable {
			return fmt.Errorf("QLSupportsSearchableItems = %v, want %v", got, *contract.searchable)
		}
	}
	if contract.shareMaxFiles != nil {
		rule, ok := extension["NSExtensionActivationRule"].(map[string]any)
		if !ok {
			return errors.New("missing NSExtensionActivationRule dictionary")
		}
		if got := intValue(rule["NSExtensionActivationSupportsFileWithMaxCount"]); got != *contract.shareMaxFiles {
			return fmt.Errorf("NSExtensionActivationSupportsFileWithMaxCount = %d, want %d", got, *contract.shareMaxFiles)
		}
	}
	return nil
}

func checkEntitlements(entitlements map[string]any, contract extensionContract) error {
	if !boolValue(entitlements["com.apple.security.app-sandbox"]) {
		return errors.New("missing app sandbox entitlement")
	}
	groups := stringSlice(entitlements["com.apple.security.application-groups"])
	if contract.appGroup && !containsString(groups, appGroupIdentifier) {
		return fmt.Errorf("missing app group %s", appGroupIdentifier)
	}
	if !contract.appGroup && len(groups) > 0 {
		return fmt.Errorf("unexpected app groups %v", groups)
	}
	if contract.readWrite && !boolValue(entitlements["com.apple.security.files.user-selected.read-write"]) {
		return errors.New("missing user-selected read-write entitlement")
	}
	return nil
}

func parsePlist(path string) (map[string]any, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	decoder := xml.NewDecoder(file)
	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "dict" {
			continue
		}
		value, err := parseDict(decoder)
		if err != nil {
			return nil, err
		}
		return value, nil
	}
}

func parseDict(decoder *xml.Decoder) (map[string]any, error) {
	result := make(map[string]any)
	var key string
	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		switch item := token.(type) {
		case xml.StartElement:
			if item.Name.Local == "key" {
				key, err = readText(decoder, "key")
				if err != nil {
					return nil, err
				}
				continue
			}
			if key == "" {
				return nil, fmt.Errorf("plist value %q without key", item.Name.Local)
			}
			value, err := parseValue(decoder, item)
			if err != nil {
				return nil, err
			}
			result[key] = value
			key = ""
		case xml.EndElement:
			if item.Name.Local == "dict" {
				return result, nil
			}
		}
	}
}

func parseArray(decoder *xml.Decoder) ([]any, error) {
	var result []any
	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		switch item := token.(type) {
		case xml.StartElement:
			value, err := parseValue(decoder, item)
			if err != nil {
				return nil, err
			}
			result = append(result, value)
		case xml.EndElement:
			if item.Name.Local == "array" {
				return result, nil
			}
		}
	}
}

func parseValue(decoder *xml.Decoder, start xml.StartElement) (any, error) {
	switch start.Name.Local {
	case "dict":
		return parseDict(decoder)
	case "array":
		return parseArray(decoder)
	case "string", "integer":
		return readText(decoder, start.Name.Local)
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return nil, fmt.Errorf("unsupported plist value %q", start.Name.Local)
	}
}

func readText(decoder *xml.Decoder, endName string) (string, error) {
	var result string
	for {
		token, err := decoder.Token()
		if err != nil {
			return "", err
		}
		switch item := token.(type) {
		case xml.CharData:
			result += string(item)
		case xml.EndElement:
			if item.Name.Local == endName {
				return result, nil
			}
		}
	}
}

func stringValue(value any) string {
	result, _ := value.(string)
	return result
}

func intValue(value any) int {
	var result int
	_, _ = fmt.Sscanf(stringValue(value), "%d", &result)
	return result
}

func boolValue(value any) bool {
	result, _ := value.(bool)
	return result
}

func stringSlice(value any) []string {
	values, _ := value.([]any)
	result := make([]string, 0, len(values))
	for _, item := range values {
		if text := stringValue(item); text != "" {
			result = append(result, text)
		}
	}
	return result
}

func sameStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
