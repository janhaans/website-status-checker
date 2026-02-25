package checker

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheck(t *testing.T) {
	statusServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/final", http.StatusMovedPermanently)
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
		case "/boom":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer statusServer.Close()

	timeoutServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer timeoutServer.Close()

	tests := []struct {
		name             string
		targetURL        string
		timeout          time.Duration
		followRedirects  bool
		expectStatusCode int
		expectReachable  bool
		expectErr        bool
		expectTimeout    bool
	}{
		{
			name:             "200 OK response",
			targetURL:        statusServer.URL + "/ok",
			timeout:          2 * time.Second,
			expectStatusCode: 200,
			expectReachable:  true,
			expectErr:        false,
		},
		{
			name:             "301 redirect without follow",
			targetURL:        statusServer.URL + "/redirect",
			timeout:          2 * time.Second,
			followRedirects:  false,
			expectStatusCode: 301,
			expectReachable:  true,
			expectErr:        false,
		},
		{
			name:             "redirect with follow returns final 200",
			targetURL:        statusServer.URL + "/redirect",
			timeout:          2 * time.Second,
			followRedirects:  true,
			expectStatusCode: 200,
			expectReachable:  true,
			expectErr:        false,
		},
		{
			name:             "404 Not Found",
			targetURL:        statusServer.URL + "/missing",
			timeout:          2 * time.Second,
			expectStatusCode: 404,
			expectReachable:  true,
			expectErr:        true,
		},
		{
			name:             "500 Internal Server Error",
			targetURL:        statusServer.URL + "/boom",
			timeout:          2 * time.Second,
			expectStatusCode: 500,
			expectReachable:  true,
			expectErr:        true,
		},
		{
			name:            "timeout exceeded",
			targetURL:       timeoutServer.URL + "/slow",
			timeout:         10 * time.Millisecond,
			expectReachable: false,
			expectErr:       true,
			expectTimeout:   true,
		},
		{
			name:            "invalid URL",
			targetURL:       "not-a-valid-url",
			timeout:         2 * time.Second,
			expectReachable: false,
			expectErr:       true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := Check(tc.targetURL, Options{Timeout: tc.timeout, FollowRedirects: tc.followRedirects})

			if result.ResponseTime <= 0 {
				t.Fatalf("expected positive response time, got %v", result.ResponseTime)
			}
			if tc.expectStatusCode != 0 && result.StatusCode != tc.expectStatusCode {
				t.Fatalf("expected status code %d, got %d", tc.expectStatusCode, result.StatusCode)
			}
			if result.Reachable != tc.expectReachable {
				t.Fatalf("expected reachable=%v, got %v", tc.expectReachable, result.Reachable)
			}
			if tc.expectErr && result.Err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.expectErr && result.Err != nil {
				t.Fatalf("expected no error, got %v", result.Err)
			}
			if tc.expectTimeout && !IsTimeoutError(result.Err) {
				t.Fatalf("expected timeout error, got %v", result.Err)
			}
		})
	}
}
