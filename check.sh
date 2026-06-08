#!/usr/bin/env bash
# check.sh — full Go standards gate for wizardprogressbar
#
# Mirrors every step run by `make check`:
#   1. gofmt        — formatting
#   2. go vet       — correctness
#   3. go build     — compilation
#   4. go test      — unit tests (race detector)
#   5. staticcheck  — static analysis (if installed)
#   6. golangci-lint — full lint suite (if installed)
#
# Usage:
#   bash check.sh          # run all steps
#   bash check.sh --fix    # auto-format before checking
#
# Exit code: 0 = all passed, 1 = one or more steps failed.

set -euo pipefail

# ── Colour helpers ─────────────────────────────────────────────────────────

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
BOLD='\033[1m'
RESET='\033[0m'

pass() { echo -e "  ${GREEN}✔${RESET}  $1"; }
fail() { echo -e "  ${RED}✗${RESET}  $1"; }
info() { echo -e "${CYAN}▶${RESET} $1"; }
warn() { echo -e "${YELLOW}⚠${RESET}  $1"; }
header() { echo -e "\n${BOLD}${CYAN}══════════════════════════════════════════${RESET}"; \
           echo -e "${BOLD}${CYAN}  $1${RESET}"; \
           echo -e "${BOLD}${CYAN}══════════════════════════════════════════${RESET}"; }

# ── Argument parsing ───────────────────────────────────────────────────────

FIX=false
for arg in "$@"; do
  case $arg in
    --fix) FIX=true ;;
    *) echo "Unknown argument: $arg"; exit 1 ;;
  esac
done

# ── Change to script directory (repo root) ─────────────────────────────────

cd "$(dirname "$0")"

# ── Step tracking ──────────────────────────────────────────────────────────

STEPS=()      # step names in order
RESULTS=()    # "PASS" | "FAIL" | "SKIP"
ERRORS=()     # error message or ""
OVERALL=0     # set to 1 on any failure

record() {
  local name="$1" result="$2" msg="${3:-}"
  STEPS+=("$name")
  RESULTS+=("$result")
  ERRORS+=("$msg")
  if [[ "$result" == "FAIL" ]]; then
    OVERALL=1
    fail "$name"
    [[ -n "$msg" ]] && echo -e "       ${RED}$msg${RESET}"
  elif [[ "$result" == "SKIP" ]]; then
    warn "$name (skipped — tool not found)"
  else
    pass "$name"
  fi
}

run_step() {
  local name="$1"
  shift
  local output
  if output=$("$@" 2>&1); then
    record "$name" "PASS"
  else
    record "$name" "FAIL" "$output"
  fi
}

# ══════════════════════════════════════════════════════════════════════════════
header "wizardprogressbar — Go Standards Check"
# ══════════════════════════════════════════════════════════════════════════════

# ── 1. gofmt ──────────────────────────────────────────────────────────────

info "1/6  gofmt"
if [[ "$FIX" == true ]]; then
  gofmt -w .
  record "gofmt (auto-fixed)" "PASS"
else
  unformatted=$(gofmt -l . 2>&1)
  if [[ -z "$unformatted" ]]; then
    record "gofmt" "PASS"
  else
    record "gofmt" "FAIL" "Unformatted files:\n$unformatted\n       Run: bash check.sh --fix"
  fi
fi

# ── 2. go vet ─────────────────────────────────────────────────────────────

info "2/6  go vet"
run_step "go vet" go vet ./...

# ── 3. go build ───────────────────────────────────────────────────────────

info "3/6  go build"
run_step "go build" go build ./...

# ── 4. go test ────────────────────────────────────────────────────────────

info "4/6  go test (race detector)"
if output=$(go test -v -count=1 -race ./... 2>&1); then
  record "go test" "PASS"
  # Print test output on success so progress is visible
  echo "$output" | grep -E '(^=== RUN|--- (PASS|FAIL)|^ok|^FAIL)' | \
    sed 's/--- PASS/    ✔/; s/--- FAIL/    ✗/'
else
  record "go test" "FAIL" "$output"
fi

# ── 5. staticcheck ────────────────────────────────────────────────────────

info "5/6  staticcheck"
if command -v staticcheck &>/dev/null; then
  run_step "staticcheck" staticcheck ./...
else
  record "staticcheck" "SKIP"
  warn "  Install: go install honnef.co/go/tools/cmd/staticcheck@latest"
fi

# ── 6. golangci-lint ──────────────────────────────────────────────────────

info "6/6  golangci-lint"
if command -v golangci-lint &>/dev/null; then
  run_step "golangci-lint" golangci-lint run --timeout=5m ./...
else
  record "golangci-lint" "SKIP"
  warn "  Install: go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8"
fi

# ══════════════════════════════════════════════════════════════════════════════
header "Summary"
# ══════════════════════════════════════════════════════════════════════════════

printf "  %-25s %s\n" "Step" "Result"
printf "  %-25s %s\n" "─────────────────────────" "──────"
for i in "${!STEPS[@]}"; do
  name="${STEPS[$i]}"
  result="${RESULTS[$i]}"
  case $result in
    PASS) printf "  ${GREEN}%-25s PASS${RESET}\n" "$name" ;;
    FAIL) printf "  ${RED}%-25s FAIL${RESET}\n"   "$name" ;;
    SKIP) printf "  ${YELLOW}%-25s SKIP${RESET}\n" "$name" ;;
  esac
done

echo ""
if [[ $OVERALL -eq 0 ]]; then
  echo -e "${GREEN}${BOLD}All checks passed.${RESET}"
else
  echo -e "${RED}${BOLD}One or more checks failed.${RESET}"
fi
echo ""

exit $OVERALL
