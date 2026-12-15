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
	base := http.DefaultTransport

	// A non-canonical spelling is accepted and stored cleaned, so the file that
	// is read matches the path that was validated.
	rt, err := NewBearerTokenFile(AllowedBearerTokenFilePathRun+"/", base)
	if err != nil {
		t.Fatalf("NewBearerTokenFile(%q) = %v, want nil", AllowedBearerTokenFilePathRun+"/", err)
	}

	fileRT, ok := rt.(*bearerTokenFileRoundTripper)
	if !ok {
		t.Fatalf("NewBearerTokenFile() returned %T, want *bearerTokenFileRoundTripper", rt)
	}
	if fileRT.tokenFile != AllowedBearerTokenFilePathRun {
		t.Errorf("tokenFile = %q, want cleaned path %q", fileRT.tokenFile, AllowedBearerTokenFilePathRun)
	}
	if fileRT.rt != base {
		t.Errorf("base transport was not preserved by NewBearerTokenFile")
	}
}

func TestNewBearerTokenFileUnsafe_AllowsArbitraryPath(t *testing.T) {
	base := http.DefaultTransport
	rt := NewBearerTokenFileUnsafe(tokenPath, base)

	fileRT, ok := rt.(*bearerTokenFileRoundTripper)
	if !ok {
		t.Fatalf("NewBearerTokenFileUnsafe() returned %T, want *bearerTokenFileRoundTripper", rt)
	}
	if fileRT.tokenFile != tokenPath {
		t.Errorf("tokenFile = %q, want %q", fileRT.tokenFile, tokenPath)
	}
	if fileRT.rt != base {
		t.Errorf("base transport was not preserved by NewBearerTokenFileUnsafe")
	}
}

func TestNewBearerTokenFile_RejectsEmptyPath(t *testing.T) {
	rt, err := NewBearerTokenFile("", http.DefaultTransport)
	if err == nil {
		t.Fatalf("NewBearerTokenFile(%q) = nil error, want error", "")
	}
	if rt != nil {
		t.Errorf("NewBearerTokenFile(%q) returned a non-nil RoundTripper alongside an error", "")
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
