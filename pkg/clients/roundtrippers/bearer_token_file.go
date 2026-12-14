package roundtrippers

import (
	"fmt"
	"net/http"
	"os"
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
// read arbitrary files. The file is read on every request, so rotated projected tokens are picked up.
func NewBearerTokenFile(tokenFile string, rt http.RoundTripper) (http.RoundTripper, error) {
	if err := ValidateBearerTokenFile(tokenFile); err != nil {
		return nil, err
	}

	return &bearerTokenFileRoundTripper{tokenFile, rt}, nil
}
