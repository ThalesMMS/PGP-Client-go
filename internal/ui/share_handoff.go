package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	pgpcore "github.com/ThalesMMS/PGP-Client-go/internal/pgp"
)

const shareExtensionHandoffFileName = "share-handoff.json"

type shareExtensionHandoff struct {
	Files      []string `json:"files"`
	Recipients []string `json:"recipients"`
}

func (d *Desktop) applyShareExtensionHandoff(path string) bool {
	handoffPath := shareExtensionHandoffPath()
	if handoffPath == "" {
		return false
	}
	data, err := os.ReadFile(handoffPath)
	if err != nil {
		return false
	}
	var handoff shareExtensionHandoff
	if err := json.Unmarshal(data, &handoff); err != nil {
		return false
	}
	if !handoffMatchesPath(handoff.Files, path) {
		return false
	}
	d.workflow.Encrypt.FileInputPaths = shareHandoffExistingFiles(handoff.Files)
	d.workflow.Encrypt.FileRecipientKeys = d.knownRecipientFingerprints(handoff.Recipients)
	_ = os.Remove(handoffPath)
	return true
}

func shareExtensionHandoffPath() string {
	container := pgpcore.SharedAppGroupContainerPath()
	if strings.TrimSpace(container) == "" {
		return ""
	}
	return filepath.Join(container, shareExtensionHandoffFileName)
}

func handoffMatchesPath(files []string, path string) bool {
	target := filepath.Clean(path)
	for _, file := range files {
		if filepath.Clean(strings.TrimSpace(file)) == target {
			return true
		}
	}
	return false
}

func shareHandoffExistingFiles(files []string) []string {
	result := make([]string, 0, len(files))
	seen := make(map[string]struct{}, len(files))
	for _, file := range files {
		path := filepath.Clean(strings.TrimSpace(file))
		if path == "." {
			continue
		}
		if _, ok := seen[path]; ok {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		seen[path] = struct{}{}
		result = append(result, path)
	}
	return result
}

func (d *Desktop) knownRecipientFingerprints(fingerprints []string) []string {
	known := make(map[string]struct{}, len(d.keys))
	for _, key := range d.keys {
		if key.CanEncrypt && !key.Revoked && !key.Expired {
			known[key.Fingerprint] = struct{}{}
		}
	}
	result := make([]string, 0, len(fingerprints))
	seen := make(map[string]struct{}, len(fingerprints))
	for _, fingerprint := range fingerprints {
		fingerprint = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(fingerprint), " ", ""))
		if _, ok := known[fingerprint]; !ok {
			continue
		}
		if _, ok := seen[fingerprint]; ok {
			continue
		}
		seen[fingerprint] = struct{}{}
		result = append(result, fingerprint)
	}
	return result
}
