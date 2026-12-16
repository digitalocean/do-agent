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
	rt, err := NewBearerTokenFile(tokenPath, http.DefaultTransport, AllowCustomBearerTokenFilePath())
	if err != nil {
		t.Fatalf("NewBearerTokenFile(%q) = %v, want nil", tokenPath, err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedHeader := fmt.Sprintf("Bearer %s", token)
		if r.Header.Get("Authorization") != expectedHeader {
			t.Errorf("Header.Authorization = %s, want %s", r.Header.Get("Authorization"), expectedHeader)
		}
	}))
	defer ts.Close()

	_, err = rt.RoundTrip(httptest.NewRequest(http.MethodGet, ts.URL, nil))
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
}

func Test_bearerTokenFileRoundTripper_RoundTrip_Missing_File(t *testing.T) {
	rt, err := NewBearerTokenFile(invalidTokenPath, http.DefaultTransport, AllowCustomBearerTokenFilePath())
	if err != nil {
		t.Fatalf("NewBearerTokenFile(%q) = %v, want nil", invalidTokenPath, err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer ts.Close()

	_, err = rt.RoundTrip(httptest.NewRequest(http.MethodGet, ts.URL, nil))
	if err == nil {
		t.Errorf("Expected error, got none")
	}
}

func TestNewBearerTokenFile_AllowsKubernetesTokenPathByDefault(t *testing.T) {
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

func TestNewBearerTokenFile_RejectsCustomPathByDefault(t *testing.T) {
	rt, err := NewBearerTokenFile(invalidTokenPath, http.DefaultTransport)
	if err == nil {
		t.Fatalf("NewBearerTokenFile(%q) = nil error, want error", invalidTokenPath)
	}
	if rt != nil {
		t.Errorf("NewBearerTokenFile(%q) returned a non-nil RoundTripper alongside an error", invalidTokenPath)
	}
}

func TestNewBearerTokenFile_AcceptsCustomPathWhenAllowed(t *testing.T) {
	rt, err := NewBearerTokenFile(invalidTokenPath, http.DefaultTransport, AllowCustomBearerTokenFilePath())
	if err != nil {
		t.Fatalf("NewBearerTokenFile(%q, AllowCustomBearerTokenFilePath()) = %v, want nil", invalidTokenPath, err)
	}
	if rt == nil {
		t.Fatal("NewBearerTokenFile() returned a nil RoundTripper")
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
