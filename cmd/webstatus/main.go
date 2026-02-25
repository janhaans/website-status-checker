package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/yourorg/website-status-checker/internal/checker"
)

type exitError struct {
	code int
	err  error
}

func (e exitError) Error() string {
	if e.err == nil {
		return ""
	}
	return e.err.Error()
}

// Execute runs the CLI command with provided args and output writer.
func Execute(args []string, out io.Writer) int {
	cmd := NewRootCmd(out)
	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		var ee exitError
		if errors.As(err, &ee) {
			return ee.code
		}
		return 3
	}
	return 0
}

// NewRootCmd creates the Cobra root command for website status checks.
func NewRootCmd(out io.Writer) *cobra.Command {
	var timeoutSeconds int
	var verbose bool
	var jsonOutput bool
	var followRedirects bool

	cmd := &cobra.Command{
		Use:           "webstatus [flags] <url> [url...]",
		Short:         "Check HTTP status of one or more websites",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				fmt.Fprintln(out, "Usage: webstatus [flags] <url> [url...]")
				_ = cmd.Help()
				return exitError{code: 3, err: errors.New("no arguments provided")}
			}

			timeout := time.Duration(timeoutSeconds) * time.Second
			if timeout <= 0 {
				timeout = 10 * time.Second
			}

			results := make([]checker.CheckResult, 0, len(args))
			exitCode := 0

			for _, targetURL := range args {
				res := checker.Check(targetURL, checker.Options{
					Timeout:         timeout,
					FollowRedirects: followRedirects,
				})
				if res.Err != nil && strings.Contains(res.Err.Error(), "invalid URL") {
					fmt.Fprintf(out, "❌ Error: '%s' is not a valid URL\n", targetURL)
					fmt.Fprintln(out, "Usage: webstatus [flags] <url> [url...]")
					return exitError{code: 3, err: res.Err}
				}
				results = append(results, res)
				exitCode = maxExitCode(exitCode, classifyExitCode(res))
			}

			if jsonOutput {
				if err := printJSON(out, results); err != nil {
					return exitError{code: 3, err: fmt.Errorf("marshal JSON output: %w", err)}
				}
			} else {
				for _, res := range results {
					fmt.Fprintln(out, formatResultLine(res, timeoutSeconds, verbose))
				}
			}

			if exitCode != 0 {
				return exitError{code: exitCode, err: fmt.Errorf("command completed with exit code %d", exitCode)}
			}
			return nil
		},
	}

	cmd.SetOut(out)
	cmd.SetErr(out)
	cmd.Flags().IntVar(&timeoutSeconds, "timeout", 10, "Timeout in seconds")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "Show response time")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output results as JSON")
	cmd.Flags().BoolVar(&followRedirects, "follow-redirects", false, "Follow HTTP redirects and report final response")

	return cmd
}

func formatResultLine(res checker.CheckResult, timeoutSeconds int, verbose bool) string {
	if res.Err != nil && checker.IsTimeoutError(res.Err) {
		seconds := timeoutSeconds
		if seconds <= 0 {
			seconds = 10
		}
		return fmt.Sprintf("⏱️  %s — TIMEOUT (exceeded %ds)", res.URL, seconds)
	}

	if !res.Reachable {
		return fmt.Sprintf("❌ %s — UNREACHABLE (connection failed)", res.URL)
	}

	statusLine := fmt.Sprintf("%d %s", res.StatusCode, httpStatusText(res.StatusCode))
	switch {
	case res.StatusCode >= 200 && res.StatusCode < 300:
		if verbose {
			return fmt.Sprintf("✅ %s — %s (%dms)", res.URL, statusLine, res.ResponseTime.Milliseconds())
		}
		return fmt.Sprintf("✅ %s — %s", res.URL, statusLine)
	case res.StatusCode >= 300 && res.StatusCode < 400:
		return fmt.Sprintf("↪️  %s — %s", res.URL, statusLine)
	case res.StatusCode >= 400 && res.StatusCode < 500:
		return fmt.Sprintf("⚠️  %s — %s", res.URL, statusLine)
	default:
		return fmt.Sprintf("❌ %s — %s", res.URL, statusLine)
	}
}

func httpStatusText(code int) string {
	text := http.StatusText(code)
	if text == "" {
		return "Unknown"
	}
	return text
}

func classifyExitCode(res checker.CheckResult) int {
	if res.Err != nil && checker.IsTimeoutError(res.Err) {
		return 2
	}
	if !res.Reachable {
		return 2
	}
	if res.StatusCode >= 400 {
		return 1
	}
	return 0
}

func maxExitCode(current, next int) int {
	if next > current {
		return next
	}
	return current
}

func printJSON(out io.Writer, results []checker.CheckResult) error {
	type jsonResult struct {
		URL            string `json:"url"`
		StatusCode     int    `json:"statusCode"`
		StatusText     string `json:"statusText"`
		ResponseTimeMS int64  `json:"responseTimeMs"`
		Reachable      bool   `json:"reachable"`
		Error          string `json:"error,omitempty"`
	}

	payload := make([]jsonResult, 0, len(results))
	for _, r := range results {
		item := jsonResult{
			URL:            r.URL,
			StatusCode:     r.StatusCode,
			StatusText:     r.StatusText,
			ResponseTimeMS: r.ResponseTime.Milliseconds(),
			Reachable:      r.Reachable,
		}
		if r.Err != nil {
			item.Error = r.Err.Error()
		}
		payload = append(payload, item)
	}

	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(payload)
}

func main() {
	os.Exit(Execute(os.Args[1:], os.Stdout))
}
