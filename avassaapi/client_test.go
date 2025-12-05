package avassaapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestAuthTransportAddsAuthorizationHeader(t *testing.T) {
	recorder := func(req *http.Request) (*http.Response, error) {
		if got := req.Header.Get("Authorization"); got != "Bearer token-123" {
			t.Fatalf("expected authorization header, got %q", got)
		}

		return &http.Response{
			StatusCode: http.StatusNoContent,
			Body:       http.NoBody,
			Header:     make(http.Header),
		}, nil
	}

	transport := newAuthTransport("token-123", roundTripFunc(recorder))
	if _, err := transport.RoundTrip(httptest.NewRequest(http.MethodGet, "http://example.com", nil)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAuthTransportUsesDefaultTransportWhenBaseNil(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer token-xyz" {
			t.Fatalf("expected authorization header, got %q", got)
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	client := &http.Client{Transport: newAuthTransport("token-xyz", nil)}

	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := client.Do(req); err != nil {
		t.Fatalf("request failed: %v", err)
	}
}

func TestAuthTransportSkipsHeaderWhenTokenEmpty(t *testing.T) {
	recorder := func(req *http.Request) (*http.Response, error) {
		if got := req.Header.Get("Authorization"); got != "" {
			t.Fatalf("expected empty authorization header, got %q", got)
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       http.NoBody,
			Header:     make(http.Header),
		}, nil
	}

	transport := newAuthTransport("", roundTripFunc(recorder))
	if _, err := transport.RoundTrip(httptest.NewRequest(http.MethodGet, "http://example.com", nil)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
