package checker

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"
)

const defaultTimeout = 10 * time.Second

// CheckResult contains the outcome of checking a single URL.
type CheckResult struct {
	URL          string
	StatusCode   int
	StatusText   string
	ResponseTime time.Duration
	Err          error
	Reachable    bool
}

// Options configures request behavior for website status checks.
type Options struct {
	Timeout         time.Duration
	FollowRedirects bool
}

// Check validates a URL, performs an HTTP request, and returns the check result.
func Check(rawURL string, opts Options) CheckResult {
	start := time.Now()
	result := CheckResult{URL: rawURL}

	if err := validateURL(rawURL); err != nil {
		result.ResponseTime = time.Since(start)
		result.Err = fmt.Errorf("invalid URL: %w", err)
		result.Reachable = false
		return result
	}

	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}

	client := &http.Client{Timeout: timeout}
	if !opts.FollowRedirects {
		client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, rawURL, nil)
	if err != nil {
		result.ResponseTime = time.Since(start)
		result.Err = fmt.Errorf("failed to create request: %w", err)
		result.Reachable = false
		return result
	}

	resp, err := client.Do(req)
	result.ResponseTime = time.Since(start)
	if err != nil {
		result.Err = fmt.Errorf("request failed: %w", err)
		result.Reachable = false
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	result.StatusText = fmt.Sprintf("%d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	result.Reachable = true

	if resp.StatusCode >= 400 {
		result.Err = fmt.Errorf("http status error: %d %s", resp.StatusCode, http.StatusText(resp.StatusCode))
	}

	return result
}

// IsTimeoutError reports whether err indicates a timeout condition.
func IsTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

func validateURL(rawURL string) error {
	if rawURL == "" {
		return errors.New("empty URL")
	}

	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("parse request URI: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("unsupported URL scheme %q", parsed.Scheme)
	}
	if parsed.Host == "" {
		return errors.New("missing host")
	}

	return nil
}
