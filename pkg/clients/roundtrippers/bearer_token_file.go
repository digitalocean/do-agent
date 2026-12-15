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

// NewBearerTokenFile returns an http.RoundTripper that adds the bearer token from a file to a request's header.
// tokenFile must be one of the allowed Kubernetes service account token paths, so the agent cannot be used to
// read arbitrary files. The stored path is cleaned so the file that is read matches the path that was validated.
// The file is read on every request, so rotated projected tokens are picked up.
func NewBearerTokenFile(tokenFile string, rt http.RoundTripper) (http.RoundTripper, error) {
	if tokenFile == "" {
		return nil, errors.New("bearer token file path must not be empty")
	}

	if err := ValidateBearerTokenFile(tokenFile); err != nil {
		return nil, err
	}

	return &bearerTokenFileRoundTripper{filepath.Clean(tokenFile), rt}, nil
}

// NewBearerTokenFileUnsafe returns an http.RoundTripper that adds the bearer
// token from tokenFile to a request's header without validating the path.
//
// Deprecated: compatibility for configurations that used --bearer-token-file
// before the Kubernetes service account token path restriction. It will be
// removed in a future major release.
func NewBearerTokenFileUnsafe(tokenFile string, rt http.RoundTripper) http.RoundTripper {
	return &bearerTokenFileRoundTripper{filepath.Clean(tokenFile), rt}
}
