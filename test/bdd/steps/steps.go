package steps

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/cucumber/godog"
	"github.com/yourorg/website-status-checker/internal/checker"
)

// ScenarioState stores mutable state for a single BDD scenario.
type ScenarioState struct {
	lastResult checker.CheckResult
	mockServer *httptest.Server
	cliOutput  string
	exitCode   int

	statusByPath   map[string]int
	delayByPath    map[string]time.Duration
	redirectByPath map[string]redirectRule
	unreachable    string
}

type redirectRule struct {
	location string
	status   int
}

var (
	binaryBuildOnce sync.Once
	binaryPath      string
	binaryBuildErr  error
)

func newScenarioState() *ScenarioState {
	return &ScenarioState{
		statusByPath:   map[string]int{},
		delayByPath:    map[string]time.Duration{},
		redirectByPath: map[string]redirectRule{},
		exitCode:       -1,
	}
}

func (s *ScenarioState) reset() {
	s.statusByPath = map[string]int{}
	s.delayByPath = map[string]time.Duration{}
	s.redirectByPath = map[string]redirectRule{}
	s.cliOutput = ""
	s.exitCode = -1
	s.unreachable = ""
	s.lastResult = checker.CheckResult{}
}

func (s *ScenarioState) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if delay, ok := s.delayByPath[r.URL.Path]; ok {
			time.Sleep(delay)
		}
		if rule, ok := s.redirectByPath[r.URL.Path]; ok {
			http.Redirect(w, r, rule.location, rule.status)
			return
		}
		code, ok := s.statusByPath[r.URL.Path]
		if !ok {
			code = http.StatusNotFound
		}
		w.WriteHeader(code)
	})
}

func (s *ScenarioState) runCommand(raw string) error {
	builtBinary, err := ensureBinary()
	if err != nil {
		return err
	}

	if s.unreachable == "" {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return fmt.Errorf("create unreachable URL: %w", err)
		}
		s.unreachable = "http://" + listener.Addr().String()
		_ = listener.Close()
	}

	replaced := strings.ReplaceAll(raw, "<mock-url>", s.mockServer.URL)
	replaced = strings.ReplaceAll(replaced, "<stopped-mock-url>", s.unreachable)
	replaced = strings.ReplaceAll(replaced, "<unreachable-url>", s.unreachable)

	parts := strings.Fields(replaced)
	if len(parts) == 0 {
		return fmt.Errorf("empty command")
	}
	if parts[0] != "webstatus" {
		return fmt.Errorf("command must start with webstatus")
	}

	args := parts[1:]
	cmd := exec.Command(builtBinary, args...)
	cmd.Dir = repoRoot()
	output, err := cmd.CombinedOutput()
	s.cliOutput = string(output)

	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			return fmt.Errorf("run CLI command: %w", err)
		}
		s.exitCode = exitErr.ExitCode()
	} else {
		s.exitCode = 0
	}

	for _, arg := range args {
		if strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://") {
			s.lastResult = checker.Check(arg, checker.Options{Timeout: 2 * time.Second})
			break
		}
	}

	return nil
}

func ensureBinary() (string, error) {
	binaryBuildOnce.Do(func() {
		tempFile, err := os.CreateTemp("", "webstatus-*")
		if err != nil {
			binaryBuildErr = fmt.Errorf("create temp binary path: %w", err)
			return
		}
		binaryPath = tempFile.Name()
		_ = tempFile.Close()

		buildCmd := exec.Command("go", "build", "-o", binaryPath, "./cmd/webstatus")
		buildCmd.Dir = repoRoot()
		buildOutput, err := buildCmd.CombinedOutput()
		if err != nil {
			binaryBuildErr = fmt.Errorf("build CLI binary: %w: %s", err, strings.TrimSpace(string(buildOutput)))
			return
		}
	})

	return binaryPath, binaryBuildErr
}

func repoRoot() string {
	_, currentFile, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(currentFile), "..", "..", ".."))
}

// InitializeScenario wires all Godog steps and hooks.
func InitializeScenario(sc *godog.ScenarioContext) {
	state := newScenarioState()

	sc.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		state.reset()
		state.mockServer = httptest.NewServer(state.handler())
		return ctx, nil
	})

	sc.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if state.mockServer != nil {
			state.mockServer.Close()
		}
		return ctx, nil
	})

	sc.Step(`^the CLI binary "([^"]*)" is available$`, func(_ string) error {
		return nil
	})

	sc.Step(`^a mock HTTP server is running$`, func() error {
		if state.mockServer == nil {
			return fmt.Errorf("mock server not initialized")
		}
		return nil
	})

	sc.Step(`^the endpoint "([^"]*)" returns status (\d+)$`, func(path string, code int) error {
		state.statusByPath[path] = code
		return nil
	})

	sc.Step(`^the endpoint "([^"]*)" redirects to "([^"]*)" with status (\d+)$`, func(path string, location string, code int) error {
		state.redirectByPath[path] = redirectRule{location: location, status: code}
		return nil
	})

	sc.Step(`^the endpoint "([^"]*)" is unreachable$`, func(_ string) error {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return fmt.Errorf("create unreachable URL: %w", err)
		}
		state.unreachable = "http://" + listener.Addr().String()
		_ = listener.Close()
		return nil
	})

	sc.Step(`^the endpoint "([^"]*)" delays for (\d+) seconds and returns status (\d+)$`, func(path string, delaySeconds int, code int) error {
		state.delayByPath[path] = time.Duration(delaySeconds) * time.Second
		state.statusByPath[path] = code
		return nil
	})

	sc.Step(`^the mock server is stopped$`, func() error {
		if state.mockServer == nil {
			return fmt.Errorf("mock server not initialized")
		}
		state.unreachable = state.mockServer.URL
		state.mockServer.Close()
		return nil
	})

	sc.Step(`^the user runs the command "([^"]*)"$`, func(command string) error {
		return state.runCommand(command)
	})

	sc.Step(`^the output should contain "([^"]*)"$`, func(expected string) error {
		if !strings.Contains(state.cliOutput, expected) {
			return fmt.Errorf("expected output to contain %q, got %q", expected, state.cliOutput)
		}
		return nil
	})

	sc.Step(`^the output should contain (\d+) status lines$`, func(count int) error {
		trimmed := strings.TrimSpace(state.cliOutput)
		if trimmed == "" {
			return fmt.Errorf("output is empty")
		}
		lines := strings.Split(trimmed, "\n")
		if len(lines) != count {
			return fmt.Errorf("expected %d lines, got %d", count, len(lines))
		}
		return nil
	})

	sc.Step(`^the exit code should be (\d+)$`, func(expected int) error {
		if state.exitCode != expected {
			return fmt.Errorf("expected exit code %d, got %d", expected, state.exitCode)
		}
		return nil
	})
}
