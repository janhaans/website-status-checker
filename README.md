# Website Status Checker

## 1. Overview

Website Status Checker is a production-ready Go CLI for developers and operators who want quick health checks for one or more websites. It uses Go, Cobra for CLI ergonomics, Godog for BDD automation, and Gherkin feature specifications to validate behavior from a user perspective.

## 2. Prerequisites

- Go 1.21+
- Git

Verify prerequisites:

```bash
go version
git --version
```

## 3. Installation

```bash
git clone https://github.com/yourorg/website-status-checker.git
cd website-status-checker
go mod tidy
```

## 4. Building the Binary

Build for current platform:

```bash
go build -o webstatus ./cmd/webstatus
```

Cross-compile builds:

```bash
GOOS=linux   GOARCH=amd64 go build -o webstatus-linux   ./cmd/webstatus
GOOS=darwin  GOARCH=arm64 go build -o webstatus-darwin  ./cmd/webstatus
GOOS=windows GOARCH=amd64 go build -o webstatus.exe     ./cmd/webstatus
```

## 5. Running the Application

Single URL:

```bash
./webstatus https://example.com
# or
go run ./cmd/webstatus -- https://example.com
```

Multiple URLs:

```bash
./webstatus https://example.com https://httpbin.org/status/404
```

Custom timeout:

```bash
./webstatus --timeout 3 https://example.com
```

Verbose output:

```bash
./webstatus --verbose https://example.com
```

Follow redirects:

```bash
./webstatus --follow-redirects https://google.com
```

JSON output:

```bash
./webstatus --json https://example.com https://httpbin.org/status/500
```

Triggering each exit code:

```bash
./webstatus https://example.com ; echo $?                  # 0 (all 2xx/3xx)
./webstatus https://httpbin.org/status/404 ; echo $?       # 1 (any 4xx/5xx)
./webstatus --timeout 1 https://10.255.255.1 ; echo $?     # 2 (timeout/unreachable)
./webstatus not-a-valid-url ; echo $?                      # 3 (invalid input)
```

## 6. Running the Tests

### 6a. All Tests at Once

```bash
go test ./...
```

### 6b. Unit Tests Only

```bash
go test ./internal/checker/... -v
```

### 6c. BDD Tests Only (all scenarios)

```bash
go test ./test/bdd/... -v
```

### 6d. Running a Single BDD Scenario by Name

You can use `-run` to execute the BDD test function and combine it with tags for exact scenario filtering:

```bash
go test ./test/bdd/... -v -run TestBDD -godog.tags=@scenario1
```

Example requested pattern:

```bash
go test ./test/bdd/... -v -run TestBDD/Check_a_live_reachable_website
```

### 6e. Running Scenarios by Tag

Use tags in `features/website-status-checker.feature` such as `@smoke`, `@timeout`, `@error`, and `@follow`.

```bash
go test ./test/bdd/... -v -godog.tags=@smoke
go test ./test/bdd/... -v -godog.tags=@timeout
go test ./test/bdd/... -v -godog.tags=@error
go test ./test/bdd/... -v -godog.tags=@follow
```

## 7. Validating Each BDD Scenario Individually

#### Scenario 1 — Check a live, reachable website (@scenario1)

**What it validates:** HTTP 200 is reported as success with ✅ and exit code 0.
**Run:**

```bash
go test ./test/bdd/... -v -godog.tags=@scenario1
```

**Expected output:**

```text
Feature: Check Website Status
  Scenario: Check a live, reachable website (HTTP 200)
    Given the endpoint "/ok" returns status 200
    When the user runs the command "webstatus <mock-url>/ok"
    Then the output should contain "✅"
    And the output should contain "200 OK"
    And the exit code should be 0
1 scenario (1 passed)
5 steps (5 passed)
ok   github.com/yourorg/website-status-checker/test/bdd
```

#### Scenario 2 — Check a website that returns a redirect (@scenario2)

**What it validates:** HTTP 301 is reported as redirect with ↪️ and exit code 0.
**Run:**

```bash
go test ./test/bdd/... -v -godog.tags=@scenario2
```

**Expected output:**

```text
Feature: Check Website Status
  Scenario: Check a website that returns a redirect (HTTP 301)
1 scenario (1 passed)
5 steps (5 passed)
ok   github.com/yourorg/website-status-checker/test/bdd
```

#### Scenario 3 — Check a website that returns a client error (@scenario3)

**What it validates:** 4xx responses are reachable but treated as application errors with exit code 1.
**Run:**

```bash
go test ./test/bdd/... -v -godog.tags=@scenario3
```

**Expected output:**

```text
Feature: Check Website Status
  Scenario Outline: Check a website that returns a client error (<status>)
2 scenarios (2 passed)
10 steps (10 passed)
ok   github.com/yourorg/website-status-checker/test/bdd
```

#### Scenario 4 — Check a website that returns a server error (@scenario4)

**What it validates:** 5xx responses are reported with ❌ and exit code 1.
**Run:**

```bash
go test ./test/bdd/... -v -godog.tags=@scenario4
```

**Expected output:**

```text
Feature: Check Website Status
  Scenario Outline: Check a website that returns a server error (<status>)
2 scenarios (2 passed)
10 steps (10 passed)
ok   github.com/yourorg/website-status-checker/test/bdd
```

#### Scenario 5 — Check an unreachable or non-existent website (@scenario5)

**What it validates:** Connection failure is reported as unreachable with exit code 2.
**Run:**

```bash
go test ./test/bdd/... -v -godog.tags=@scenario5
```

**Expected output:**

```text
Feature: Check Website Status
  Scenario: Check an unreachable or non-existent website (connection failure)
1 scenario (1 passed)
4 steps (4 passed)
ok   github.com/yourorg/website-status-checker/test/bdd
```

#### Scenario 6 — Check multiple websites in one command (@scenario6)

**What it validates:** Multiple URL checks produce one line per URL and worst-case exit code behavior.
**Run:**

```bash
go test ./test/bdd/... -v -godog.tags=@scenario6
```

**Expected output:**

```text
Feature: Check Website Status
  Scenario: Check multiple websites in one command
1 scenario (1 passed)
6 steps (6 passed)
ok   github.com/yourorg/website-status-checker/test/bdd
```

#### Scenario 7 — Check with a custom --timeout flag (@scenario7)

**What it validates:** Slow responses exceeding timeout produce ⏱️ timeout output and exit code 2.
**Run:**

```bash
go test ./test/bdd/... -v -godog.tags=@scenario7
```

**Expected output:**

```text
Feature: Check Website Status
  Scenario: Check with a custom --timeout flag (request exceeds timeout)
1 scenario (1 passed)
4 steps (4 passed)
ok   github.com/yourorg/website-status-checker/test/bdd
```

#### Scenario 8 — Display response time when --verbose flag is used (@scenario8)

**What it validates:** Verbose mode appends response time in milliseconds.
**Run:**

```bash
go test ./test/bdd/... -v -godog.tags=@scenario8
```

**Expected output:**

```text
Feature: Check Website Status
  Scenario: Display response time when --verbose flag is used
1 scenario (1 passed)
5 steps (5 passed)
ok   github.com/yourorg/website-status-checker/test/bdd
```

#### Scenario 9 — Invalid URL input (@scenario9)

**What it validates:** Invalid URL formats return usage guidance and exit code 3.
**Run:**

```bash
go test ./test/bdd/... -v -godog.tags=@scenario9
```

**Expected output:**

```text
Feature: Check Website Status
  Scenario Outline: Invalid URL input (<value>)
2 scenarios (2 passed)
8 steps (8 passed)
ok   github.com/yourorg/website-status-checker/test/bdd
```

#### Scenario 10 — No arguments provided (@scenario10)

**What it validates:** Missing arguments show usage and return exit code 3.
**Run:**

```bash
go test ./test/bdd/... -v -godog.tags=@scenario10
```

**Expected output:**

```text
Feature: Check Website Status
  Scenario: No arguments provided (display usage help)
1 scenario (1 passed)
3 steps (3 passed)
ok   github.com/yourorg/website-status-checker/test/bdd
```

#### Scenario 11 — Follow redirects when --follow-redirects flag is used (@scenario11)

**What it validates:** Redirect responses are followed and the CLI reports the final status (typically 200).
**Run:**

```bash
go test ./test/bdd/... -v -godog.tags=@scenario11
```

**Expected output:**

```text
Feature: Check Website Status
  Scenario: Follow redirects when --follow-redirects flag is used
1 scenario (1 passed)
8 steps (8 passed)
ok   github.com/yourorg/website-status-checker/test/bdd
```

## 8. Project Structure

```text
website-status-checker/
├── cmd/
│   └── webstatus/
│       └── main.go                      # CLI entrypoint built with Cobra
├── internal/
│   └── checker/
│       ├── checker.go                   # Core HTTP check logic and classification
│       └── checker_test.go              # Table-driven unit tests
├── features/
│   └── website-status-checker.feature   # Gherkin BDD feature scenarios and tags
├── test/
│   └── bdd/
│       ├── main_test.go                 # Godog test runner configuration
│       └── steps/
│           └── steps.go                 # Godog step definitions and hooks
├── go.mod                               # Module and dependency declarations
├── go.sum                               # Dependency checksums
└── README.md                            # Usage, test, and build documentation
```

## 9. Exit Code Reference

| Exit Code | Meaning                                | Triggering Example                         |
| --------- | -------------------------------------- | ------------------------------------------ |
| 0         | All URLs returned 2xx/3xx              | `webstatus https://example.com`            |
| 1         | At least one URL returned 4xx/5xx      | `webstatus https://httpbin.org/status/404` |
| 2         | At least one URL timed out/unreachable | `webstatus --timeout 1 http://127.0.0.1:9` |
| 3         | Invalid input or no arguments          | `webstatus not-a-valid-url`                |

## 10. Contributing

1. Create a branch from `main`:
   ```bash
   git checkout -b feature/your-change
   ```
2. Implement your changes and run quality checks:
   ```bash
   go test ./...
   go vet ./...
   golint ./...
   ```
3. Ensure all checks pass before opening a pull request.
4. Open a PR with clear scope, tests added, and example CLI output when relevant.

---

## Commands Used to Validate This Project

1. Initialize module and install dependencies:

```bash
go mod tidy
```

2. Run BDD tests:

```bash
go test ./test/bdd/... -v
```

3. Run all tests:

```bash
go test ./...
```

4. Build binary:

```bash
go build -o webstatus ./cmd/webstatus
```

5. Run CLI:

```bash
go run ./cmd/webstatus/ https://example.com --verbose
```
