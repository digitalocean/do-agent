package roundtrippers

import (
	"fmt"
	"path/filepath"
)

// Standard Kubernetes service account token paths. /var/run commonly resolves
// to /run, so both cleaned spellings are accepted.
const (
	AllowedBearerTokenFilePath    = "/var/run/secrets/kubernetes.io/serviceaccount/token" //nolint:gosec // G101 false positive: kubelet SA token path, not a credential
	AllowedBearerTokenFilePathRun = "/run/secrets/kubernetes.io/serviceaccount/token"     //nolint:gosec // G101 false positive: kubelet SA token path, not a credential
)

// ValidateBearerTokenFile checks that path is an acceptable bearer token file.
// An empty path is allowed and means "no bearer token file".
//
// By default only the standard Kubernetes service account token paths are
// accepted, which keeps the flag scoped to the token the Kubernetes collector
// needs. Operators who deliberately keep a token elsewhere opt out with
// allowCustomPath.
//
// The path is validated as a string only: the file is still followed through
// kubelet's projected-token symlinks when it is read.
func ValidateBearerTokenFile(path string, allowCustomPath bool) error {
	if path == "" || allowCustomPath {
		return nil
	}

	cleaned := filepath.Clean(path)
	if cleaned != AllowedBearerTokenFilePath && cleaned != AllowedBearerTokenFilePathRun {
		return fmt.Errorf("--bearer-token-file %q is not allowed: only the Kubernetes service account token paths (%s, %s) are accepted; pass --bearer-token-file-allow-custom-path to use a custom path", path, AllowedBearerTokenFilePath, AllowedBearerTokenFilePathRun)
	}

	return nil
}
