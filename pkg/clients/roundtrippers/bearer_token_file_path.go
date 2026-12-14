package roundtrippers

import (
	"fmt"
	"path/filepath"
)

// AllowedBearerTokenFilePath is the canonical Kubernetes service account token path.
// /var/run commonly resolves to /run; both cleaned spellings are accepted.
const (
	AllowedBearerTokenFilePath    = "/var/run/secrets/kubernetes.io/serviceaccount/token" //nolint:gosec // G101 false positive: kubelet SA token path, not a credential
	AllowedBearerTokenFilePathRun = "/run/secrets/kubernetes.io/serviceaccount/token"     //nolint:gosec // G101 false positive: kubelet SA token path, not a credential
)

// ValidateBearerTokenFile checks that path is one of the allowed Kubernetes
// service account token paths. It validates the path string only; readers follow
// kubelet's symlink layout normally. An empty path is allowed and means "no
// bearer token file".
func ValidateBearerTokenFile(path string) error {
	if path == "" {
		return nil
	}

	cleaned := filepath.Clean(path)
	if cleaned != AllowedBearerTokenFilePath && cleaned != AllowedBearerTokenFilePathRun {
		return fmt.Errorf("--bearer-token-file %q is not allowed; must be %s or %s", path, AllowedBearerTokenFilePath, AllowedBearerTokenFilePathRun)
	}

	return nil
}
