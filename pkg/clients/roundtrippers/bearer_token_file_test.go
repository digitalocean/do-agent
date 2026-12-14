package roundtrippers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

const (
	tokenPath        = "testdata/token"
	invalidTokenPath = "testdata/missingToken"
)

func Test_bearerTokenFileRoundTripper_RoundTrip_Happy_Path(t *testing.T) {
	rt := &bearerTokenFileRoundTripper{tokenFile: tokenPath, rt: http.DefaultTransport}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedHeader := fmt.Sprintf("Bearer %s", token)
		if r.Header.Get("Authorization") != expectedHeader {
			t.Errorf("Header.Authorization = %s, want %s", r.Header.Get("Authorization"), expectedHeader)
		}
	}))
	defer ts.Close()

	_, err := rt.RoundTrip(httptest.NewRequest(http.MethodGet, ts.URL, nil))
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
}

func Test_bearerTokenFileRoundTripper_RoundTrip_Missing_File(t *testing.T) {
	rt := &bearerTokenFileRoundTripper{tokenFile: invalidTokenPath, rt: http.DefaultTransport}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer ts.Close()

	_, err := rt.RoundTrip(httptest.NewRequest(http.MethodGet, ts.URL, nil))
	if err == nil {
		t.Errorf("Expected error, got none")
	}
}

func TestNewBearerTokenFile_AllowsKubernetesTokenPath(t *testing.T) {
	rt, err := NewBearerTokenFile(AllowedBearerTokenFilePath, http.DefaultTransport)
	if err != nil {
		t.Fatalf("NewBearerTokenFile(%q) = %v, want nil", AllowedBearerTokenFilePath, err)
	}
	if rt == nil {
		t.Errorf("NewBearerTokenFile(%q) returned a nil RoundTripper", AllowedBearerTokenFilePath)
	}
}

func TestNewBearerTokenFile_RejectsDisallowedPath(t *testing.T) {
	rt, err := NewBearerTokenFile(invalidTokenPath, http.DefaultTransport)
	if err == nil {
		t.Fatalf("NewBearerTokenFile(%q) = nil error, want error", invalidTokenPath)
	}
	if rt != nil {
		t.Errorf("NewBearerTokenFile(%q) returned a non-nil RoundTripper alongside an error", invalidTokenPath)
	}
}
