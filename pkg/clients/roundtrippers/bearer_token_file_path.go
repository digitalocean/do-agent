package roundtrippers

import (
	"fmt"
	"path/filepath"
)

// AllowedBearerTokenFilePath is the canonical Kubernetes service account token path.
// /var/run commonly resolves to /run; both cleaned spellings are accepted.
const (
	AllowedBearerTokenFilePath    = "/var/run/secrets/kubernetes.io/serviceaccount/token"
	AllowedBearerTokenFilePathRun = "/run/secrets/kubernetes.io/serviceaccount/token"
)

// ValidateBearerTokenFile checks that path is one of the allowed Kubernetes
// service account token paths. It validates the path string only; callers should
// use os.ReadFile so kubelet's symlink layout is followed normally.
func ValidateBearerTokenFile(path string) error {
	if path == "" {
		return nil
	}

	if !filepath.IsAbs(path) {
		return fmt.Errorf("--bearer-token-file must be %s (or %s)", AllowedBearerTokenFilePath, AllowedBearerTokenFilePathRun)
	}

	cleaned := filepath.Clean(path)
	if cleaned != AllowedBearerTokenFilePath && cleaned != AllowedBearerTokenFilePathRun {
		return fmt.Errorf("--bearer-token-file must be %s (or %s)", AllowedBearerTokenFilePath, AllowedBearerTokenFilePathRun)
	}

	return nil
}
