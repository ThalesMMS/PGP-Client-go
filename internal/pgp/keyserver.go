package pgp

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
	"github.com/ThalesMMS/PGP-Client-go/internal/storage"
)

const maxKeyserverResponse = 16 << 20

type KeyserverClient struct {
	baseURL           *url.URL
	client            *http.Client
	insecureTransport bool
}

type KeyserverClientOptions struct {
	AllowInsecureLookup bool
	Timeout             time.Duration
}

type InsecureKeyserverTransportError struct {
	Host string
}

func (e *InsecureKeyserverTransportError) Error() string {
	if e.Host == "" {
		return "insecure keyserver transport is not allowed"
	}
	return "insecure keyserver transport is not allowed for " + e.Host
}

type InsecureKeyserverUploadError struct {
	Host string
}

func (e *InsecureKeyserverUploadError) Error() string {
	if e.Host == "" {
		return "keyserver upload over insecure transport is prohibited"
	}
	return "keyserver upload over insecure transport is prohibited for " + e.Host
}

func NewKeyserverClient(rawURL string) (*KeyserverClient, error) {
	return NewKeyserverClientWithPolicy(rawURL, false)
}

func NewKeyserverClientWithPolicy(rawURL string, allowInsecureLookup bool) (*KeyserverClient, error) {
	return NewKeyserverClientWithOptions(rawURL, KeyserverClientOptions{AllowInsecureLookup: allowInsecureLookup})
}

func NewKeyserverClientWithOptions(rawURL string, options KeyserverClientOptions) (*KeyserverClient, error) {
	if strings.TrimSpace(rawURL) == "" {
		rawURL = "https://keys.openpgp.org"
	}
	timeout := options.Timeout
	if timeout <= 0 {
		timeout = time.Duration(model.DefaultKeyserverTimeoutSeconds) * time.Second
	}
	base, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("keyserver URL: %w", err)
	}
	if base.Host == "" {
		return nil, errors.New("invalid keyserver")
	}
	if !isSecureKeyserverURL(base) && !isInsecureKeyserverURL(base) {
		return nil, errors.New("keyserver must use HTTP or HTTPS")
	}
	insecureTransport := isInsecureKeyserverURL(base)
	if insecureTransport && !options.AllowInsecureLookup && !isLocalKeyserverHost(base.Hostname()) {
		return nil, &InsecureKeyserverTransportError{Host: base.Hostname()}
	}
	base.Path = strings.TrimSuffix(base.Path, "/")
	return &KeyserverClient{
		baseURL:           base,
		insecureTransport: insecureTransport,
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return errors.New("too many redirects")
				}
				if isSecureKeyserverURL(req.URL) || (isInsecureKeyserverURL(req.URL) && isLocalKeyserverHost(req.URL.Hostname())) {
					return nil
				}
				if isInsecureKeyserverURL(req.URL) {
					return &InsecureKeyserverTransportError{Host: req.URL.Hostname()}
				}
				return errors.New("keyserver redirect must use HTTP or HTTPS")
			},
		},
	}, nil
}

func isSecureKeyserverURL(u *url.URL) bool {
	return strings.EqualFold(u.Scheme, "https")
}

func isInsecureKeyserverURL(u *url.URL) bool {
	return strings.EqualFold(u.Scheme, "http")
}

func isLocalKeyserverHost(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

func (c *KeyserverClient) endpoint(path string) *url.URL {
	copyURL := *c.baseURL
	copyURL.Path = copyURL.Path + path
	return &copyURL
}

func (c *KeyserverClient) Search(ctx context.Context, query string) ([]model.KeyserverResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("empty query")
	}
	endpoint := c.endpoint("/pks/lookup")
	params := endpoint.Query()
	params.Set("op", "index")
	params.Set("options", "mr")
	params.Set("search", query)
	endpoint.RawQuery = params.Encode()
	body, err := c.do(ctx, http.MethodGet, endpoint.String(), nil, "")
	if err != nil {
		return nil, err
	}
	return parseMachineReadableIndex(body)
}

func (c *KeyserverClient) Fetch(ctx context.Context, fingerprintOrKeyID string) ([]byte, error) {
	search := strings.TrimSpace(fingerprintOrKeyID)
	if search == "" {
		return nil, errors.New("empty fingerprint or Key ID")
	}
	if !strings.Contains(search, "@") && !strings.HasPrefix(strings.ToLower(search), "0x") {
		search = "0x" + strings.ReplaceAll(search, " ", "")
	}
	endpoint := c.endpoint("/pks/lookup")
	params := endpoint.Query()
	params.Set("op", "get")
	params.Set("options", "mr")
	params.Set("search", search)
	endpoint.RawQuery = params.Encode()
	return c.do(ctx, http.MethodGet, endpoint.String(), nil, "")
}

func (c *KeyserverClient) Upload(ctx context.Context, armoredPublicKey []byte) error {
	if c.insecureTransport {
		return &InsecureKeyserverUploadError{Host: c.baseURL.Hostname()}
	}
	form := url.Values{}
	form.Set("keytext", string(armoredPublicKey))
	endpoint := c.endpoint("/pks/add")
	_, err := c.do(ctx, http.MethodPost, endpoint.String(), strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	return err
}

func (c *KeyserverClient) do(ctx context.Context, method, endpoint string, body io.Reader, contentType string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "PGP-Client-Go/1.0")
	req.Header.Set("Accept", "application/pgp-keys, text/plain;q=0.9, */*;q=0.1")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("keyserver: %w", err)
	}
	defer resp.Body.Close()
	limited := io.LimitReader(resp.Body, maxKeyserverResponse+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(data) > maxKeyserverResponse {
		return nil, errors.New("keyserver response exceeds 16 MiB")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := strings.TrimSpace(string(data))
		if len(message) > 500 {
			message = message[:500]
		}
		return nil, fmt.Errorf("keyserver responded %s: %s", resp.Status, message)
	}
	return data, nil
}

func (s *Service) SearchKeyserver(ctx context.Context, query string) ([]model.KeyserverResult, error) {
	return s.SearchKeyserverAt(ctx, "", query)
}

func (s *Service) SearchKeyserverAt(ctx context.Context, keyserverURL, query string) ([]model.KeyserverResult, error) {
	client, err := s.keyserverClientFor(keyserverURL)
	if err != nil {
		return nil, err
	}
	return client.Search(ctx, query)
}

func (s *Service) ImportFromKeyserver(ctx context.Context, fingerprintOrKeyID string) ([]model.KeyInfo, error) {
	return s.importFromKeyserver(ctx, fingerprintOrKeyID, "")
}

func (s *Service) ImportFromKeyserverAt(ctx context.Context, keyserverURL, fingerprintOrKeyID string) ([]model.KeyInfo, error) {
	return s.importFromKeyserverAt(ctx, keyserverURL, fingerprintOrKeyID, "")
}

func (s *Service) ImportFromKeyserverMatching(ctx context.Context, fingerprintOrKeyID, expectedFingerprint string) ([]model.KeyInfo, error) {
	return s.importFromKeyserver(ctx, fingerprintOrKeyID, expectedFingerprint)
}

func (s *Service) ImportFromKeyserverAtMatching(ctx context.Context, keyserverURL, fingerprintOrKeyID, expectedFingerprint string) ([]model.KeyInfo, error) {
	return s.importFromKeyserverAt(ctx, keyserverURL, fingerprintOrKeyID, expectedFingerprint)
}

func (s *Service) importFromKeyserver(ctx context.Context, fingerprintOrKeyID, expectedFingerprint string) ([]model.KeyInfo, error) {
	return s.importFromKeyserverAt(ctx, "", fingerprintOrKeyID, expectedFingerprint)
}

func (s *Service) importFromKeyserverAt(ctx context.Context, keyserverURL, fingerprintOrKeyID, expectedFingerprint string) ([]model.KeyInfo, error) {
	client, err := s.keyserverClientFor(keyserverURL)
	if err != nil {
		return nil, err
	}
	data, err := client.Fetch(ctx, fingerprintOrKeyID)
	if err != nil {
		return nil, err
	}
	infos, err := s.importKeyserverData(data, expectedFingerprint)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	for _, info := range infos {
		_ = s.store.UpdateMetadata(info.Fingerprint, func(metadata *model.KeyMetadata) {
			metadata.LastKeyserverSync = &now
		})
	}
	return infos, nil
}

func (s *Service) RefreshFromKeyserver(ctx context.Context, fingerprint string) (model.KeyInfo, error) {
	info, err := s.KeyInfo(fingerprint)
	if err != nil {
		return model.KeyInfo{}, err
	}
	infos, err := s.ImportFromKeyserverMatching(ctx, info.Fingerprint, info.Fingerprint)
	if err != nil {
		return model.KeyInfo{}, err
	}
	for _, refreshed := range infos {
		if keyserverFingerprintMatches(refreshed.Fingerprint, info.Fingerprint) {
			return refreshed, nil
		}
	}
	return model.KeyInfo{}, fmt.Errorf("keyserver fingerprint mismatch: expected %s", info.Fingerprint)
}

func (s *Service) importKeyserverData(data []byte, expectedFingerprint string) ([]model.KeyInfo, error) {
	keys, err := storage.ParseKeyBundle(data)
	if err != nil {
		return nil, err
	}
	if expected := normalizeFingerprint(expectedFingerprint); expected != "" {
		filtered := keys[:0]
		for _, key := range keys {
			if keyserverFingerprintMatches(key.GetFingerprint(), expected) {
				filtered = append(filtered, key)
			}
		}
		if len(filtered) == 0 {
			return nil, fmt.Errorf("keyserver fingerprint mismatch: expected %s", expected)
		}
		keys = filtered
	}
	infos := make([]model.KeyInfo, 0, len(keys))
	for _, key := range keys {
		if err := s.store.SaveKey(key); err != nil {
			return nil, err
		}
		info, err := s.KeyInfo(key.GetFingerprint())
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	if err := s.syncSharedPublicKeyProjection(); err != nil {
		return nil, err
	}
	return infos, nil
}

func keyserverFingerprintMatches(actual, expected string) bool {
	actual = normalizeFingerprint(actual)
	expected = normalizeFingerprint(expected)
	return expected != "" && (actual == expected || strings.HasSuffix(actual, expected))
}

func (s *Service) UploadToKeyserver(ctx context.Context, fingerprint string) error {
	client, err := s.keyserverClient()
	if err != nil {
		return err
	}
	publicKey, err := s.ExportPublic(fingerprint)
	if err != nil {
		return err
	}
	if err := client.Upload(ctx, publicKey); err != nil {
		return err
	}
	now := time.Now().UTC()
	return s.store.UpdateMetadata(fingerprint, func(metadata *model.KeyMetadata) {
		metadata.LastKeyserverSync = &now
	})
}

func (s *Service) keyserverClient() (*KeyserverClient, error) {
	return s.keyserverClientFor("")
}

func (s *Service) keyserverClientFor(keyserverURL string) (*KeyserverClient, error) {
	settings := s.Settings()
	keyserverURL = model.NormalizeKeyserverURL(keyserverURL)
	if keyserverURL == "" {
		keyserverURL = settings.DefaultKeyserver
	}
	return NewKeyserverClientWithOptions(keyserverURL, KeyserverClientOptions{
		AllowInsecureLookup: settings.AllowInsecureKeyserverLookup || model.KeyserverURLIsInsecureAllowed(settings.AllowedInsecureKeyservers, keyserverURL),
		Timeout:             time.Duration(settings.KeyserverTimeoutSeconds) * time.Second,
	})
}

func parseMachineReadableIndex(data []byte) ([]model.KeyserverResult, error) {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	var results []model.KeyserverResult
	var current *model.KeyserverResult
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Split(line, ":")
		switch parts[0] {
		case "pub":
			if len(parts) < 7 {
				continue
			}
			result := model.KeyserverResult{
				KeyID:     strings.ToUpper(parts[1]),
				Algorithm: hkpAlgorithm(parts[2]),
				Bits:      atoi(parts[3]),
				CreatedAt: unixTime(parts[4]),
			}
			if expires := unixTime(parts[5]); !expires.IsZero() {
				result.ExpiresAt = &expires
			}
			flags := parts[6]
			result.Revoked = strings.Contains(flags, "r")
			result.Disabled = strings.Contains(flags, "d")
			result.Expired = strings.Contains(flags, "e")
			if len(parts) > 7 {
				result.Fingerprint = strings.ToUpper(parts[7])
			}
			results = append(results, result)
			current = &results[len(results)-1]
		case "uid":
			if current == nil || len(parts) < 2 {
				continue
			}
			uid, err := url.QueryUnescape(parts[1])
			if err == nil {
				current.UserIDs = append(current.UserIDs, uid)
			}
		case "fpr":
			if current != nil && len(parts) > 1 {
				current.Fingerprint = strings.ToUpper(parts[1])
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func atoi(value string) int {
	n, _ := strconv.Atoi(value)
	return n
}

func unixTime(value string) time.Time {
	unix, _ := strconv.ParseInt(value, 10, 64)
	if unix <= 0 {
		return time.Time{}
	}
	return time.Unix(unix, 0)
}

func hkpAlgorithm(value string) string {
	switch value {
	case "1", "2", "3":
		return "RSA"
	case "16", "20":
		return "ElGamal"
	case "17":
		return "DSA"
	case "18":
		return "ECDH"
	case "19":
		return "ECDSA"
	case "22":
		return "EdDSA"
	default:
		return "OpenPGP (" + value + ")"
	}
}
