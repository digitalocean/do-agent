package roundtrippers

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type bearerTokenFileRoundTripper struct {
	tokenFile string
	rt        http.RoundTripper
}

// BearerTokenFileOption configures NewBearerTokenFile.
type BearerTokenFileOption func(*bearerTokenFileOpts)

type bearerTokenFileOpts struct {
	allowCustomPath bool
}

// AllowCustomBearerTokenFilePath relaxes the path restriction on
// NewBearerTokenFile. Without it, only the standard Kubernetes service account
// token paths are accepted.
func AllowCustomBearerTokenFilePath() BearerTokenFileOption {
	return func(o *bearerTokenFileOpts) {
		o.allowCustomPath = true
	}
}

// RoundTrip implements http.RoundTripper's interface
func (rt *bearerTokenFileRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	t, err := os.ReadFile(rt.tokenFile)
	if err != nil {
		return nil, fmt.Errorf("unable to read bearer token file %s: %s", rt.tokenFile, err)
	}

	token := strings.TrimSpace(string(t))

	req = cloneRequest(req)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	return rt.rt.RoundTrip(req)
}

// NewBearerTokenFile returns an http.RoundTripper that adds the bearer token
// from a file to a request's header.
//
// tokenFile must be one of the standard Kubernetes service account token paths
// unless AllowCustomBearerTokenFilePath is passed. The stored path is cleaned,
// so the file that is read matches the path that was validated. The file is
// read on every request, so rotated projected tokens are picked up.
func NewBearerTokenFile(tokenFile string, rt http.RoundTripper, opts ...BearerTokenFileOption) (http.RoundTripper, error) {
	var o bearerTokenFileOpts
	for _, opt := range opts {
		opt(&o)
	}

	if tokenFile == "" {
		return nil, errors.New("bearer token file path must not be empty")
	}

	if err := ValidateBearerTokenFile(tokenFile, o.allowCustomPath); err != nil {
		return nil, err
	}

	return &bearerTokenFileRoundTripper{filepath.Clean(tokenFile), rt}, nil
}
