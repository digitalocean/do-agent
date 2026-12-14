package roundtrippers

import (
	"strings"
	"testing"
)

func TestValidateBearerTokenFile_Allowed(t *testing.T) {
	allowed := []string{
		"/var/run/secrets/kubernetes.io/serviceaccount/token",
		"/run/secrets/kubernetes.io/serviceaccount/token",
		"/var/run/secrets/kubernetes.io/serviceaccount/./token",
		"/run/secrets/kubernetes.io/serviceaccount/foo/../token",
		"/var/run/secrets/kubernetes.io/serviceaccount/token/",
		"/run/secrets/kubernetes.io/serviceaccount//token",
	}

	for _, path := range allowed {
		if err := ValidateBearerTokenFile(path); err != nil {
			t.Errorf("ValidateBearerTokenFile(%q) = %v, want nil", path, err)
		}
	}
}

func TestValidateBearerTokenFile_Rejected(t *testing.T) {
	rejected := []string{
		"/etc/hostname",
		"/var/run/secrets/kubernetes.io/serviceaccount/../../../../etc/passwd",
		"var/run/secrets/kubernetes.io/serviceaccount/token",
		"./var/run/secrets/kubernetes.io/serviceaccount/token",
		"/var/run/secrets/kubernetes.io/serviceaccount",
		"/var/run/secrets/kubernetes.io/serviceaccount/",
		"/run/secrets/kubernetes.io/serviceaccount/",
		"/var/run/secrets/kubernetes.io/serviceaccount/ca.crt",
		"/run/secrets/kubernetes.io/serviceaccount/ca.crt",
		"/var/run/secrets/kubernetes.io/serviceaccount/namespace",
		"/var/run/secrets/kubernetes.io/serviceaccount/token/..",
		"/var/run/secrets/kubernetes.io/serviceaccount/token/../ca.crt",
	}

	for _, path := range rejected {
		err := ValidateBearerTokenFile(path)
		if err == nil {
			t.Errorf("ValidateBearerTokenFile(%q) = nil, want error", path)
			continue
		}
		if !strings.Contains(err.Error(), path) {
			t.Errorf("ValidateBearerTokenFile(%q) error %q, want it to name the rejected path", path, err)
		}
		if !strings.Contains(err.Error(), AllowedBearerTokenFilePath) {
			t.Errorf("ValidateBearerTokenFile(%q) error %q, want it to name allowed path %q", path, err, AllowedBearerTokenFilePath)
		}
	}
}

func TestValidateBearerTokenFile_Empty(t *testing.T) {
	if err := ValidateBearerTokenFile(""); err != nil {
		t.Errorf("ValidateBearerTokenFile(\"\") = %v, want nil", err)
	}
}
