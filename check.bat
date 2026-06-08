@echo off
:: check.bat — full Go standards gate for wizardprogressbar
::
:: Mirrors every step run by `make check`:
::   1. gofmt        — formatting
::   2. go vet       — correctness
::   3. go build     — compilation
::   4. go test      — unit tests (race detector)
::   5. staticcheck  — static analysis (if installed)
::   6. golangci-lint — full lint suite (if installed)
::
:: Usage:
::   check.bat          run all steps
::   check.bat --fix    auto-format before checking
::
:: Exit code: 0 = all passed, 1 = one or more steps failed.

setlocal EnableDelayedExpansion

:: ── Change to script directory (repo root) ─────────────────────────────────
cd /d "%~dp0"

:: ── Argument parsing ────────────────────────────────────────────────────────
set FIX=0
if "%~1"=="--fix" set FIX=1

:: ── Step counters ───────────────────────────────────────────────────────────
set PASS_COUNT=0
set FAIL_COUNT=0
set SKIP_COUNT=0
set OVERALL=0

:: ── Temp file for capturing output ─────────────────────────────────────────
set TMPOUT=%TEMP%\wpb_check_out.txt

:: ── Colour codes (works in Windows Terminal and modern cmd) ─────────────────
:: Fallback: plain text if ANSI is not supported.
set ESC=
for /f %%a in ('echo prompt $E^| cmd /q') do set ESC=%%a
set RED=%ESC%[31m
set GREEN=%ESC%[32m
set YELLOW=%ESC%[33m
set CYAN=%ESC%[36m
set BOLD=%ESC%[1m
set RESET=%ESC%[0m

:: ── Helper macros ────────────────────────────────────────────────────────────
:: (Batch has no functions with return values, so we use labels + GOTO)

call :header "wizardprogressbar — Go Standards Check"

:: ════════════════════════════════════════════════════════════════════════════
:: 1. gofmt
:: ════════════════════════════════════════════════════════════════════════════
call :info "1/6  gofmt"

if "%FIX%"=="1" (
    gofmt -w . >nul 2>&1
    call :record_pass "gofmt (auto-fixed)"
) else (
    gofmt -l . >"%TMPOUT%" 2>&1
    for /f %%i in ("%TMPOUT%") do (
        set SIZE=%%~zi
    )
    set /p FMTOUT=<"%TMPOUT%"
    if "!FMTOUT!"=="" (
        call :record_pass "gofmt"
    ) else (
        call :record_fail "gofmt" "Unformatted files — run: check.bat --fix"
        type "%TMPOUT%"
    )
)

:: ════════════════════════════════════════════════════════════════════════════
:: 2. go vet
:: ════════════════════════════════════════════════════════════════════════════
call :info "2/6  go vet"
go vet ./... >"%TMPOUT%" 2>&1
if !errorlevel!==0 (
    call :record_pass "go vet"
) else (
    call :record_fail "go vet" ""
    type "%TMPOUT%"
)

:: ════════════════════════════════════════════════════════════════════════════
:: 3. go build
:: ════════════════════════════════════════════════════════════════════════════
call :info "3/6  go build"
go build ./... >"%TMPOUT%" 2>&1
if !errorlevel!==0 (
    call :record_pass "go build"
) else (
    call :record_fail "go build" ""
    type "%TMPOUT%"
)

:: ════════════════════════════════════════════════════════════════════════════
:: 4. go test
:: ════════════════════════════════════════════════════════════════════════════
call :info "4/6  go test (race detector)"
go test -v -count=1 -race ./... >"%TMPOUT%" 2>&1
if !errorlevel!==0 (
    call :record_fail "go test" ""
    type "%TMPOUT%"
) else (
    call :record_pass "go test"
    :: Print only the summary lines so progress is visible without wall of text.
    findstr /r /c:"^=== RUN" /c:"--- PASS" /c:"--- FAIL" /c:"^ok" /c:"^FAIL" "%TMPOUT%" 2>nul
)

:: ════════════════════════════════════════════════════════════════════════════
:: 5. staticcheck
:: ════════════════════════════════════════════════════════════════════════════
call :info "5/6  staticcheck"
where staticcheck >nul 2>&1
if !errorlevel!==0 (
    staticcheck ./... >"%TMPOUT%" 2>&1
    if !errorlevel!==0 (
        call :record_fail "staticcheck" ""
        type "%TMPOUT%"
    ) else (
        call :record_pass "staticcheck"
    )
) else (
    call :record_skip "staticcheck"
    echo        Install: go install honnef.co/go/tools/cmd/staticcheck@latest
)

:: ════════════════════════════════════════════════════════════════════════════
:: 6. golangci-lint
:: ════════════════════════════════════════════════════════════════════════════
call :info "6/6  golangci-lint"
where golangci-lint >nul 2>&1
if !errorlevel!==0 (
    golangci-lint run --timeout=5m ./... >"%TMPOUT%" 2>&1
    if !errorlevel!==0 (
        call :record_fail "golangci-lint" ""
        type "%TMPOUT%"
    ) else (
        call :record_pass "golangci-lint"
    )
) else (
    call :record_skip "golangci-lint"
    echo        Install: go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8
)

:: ════════════════════════════════════════════════════════════════════════════
:: Summary
:: ════════════════════════════════════════════════════════════════════════════
call :header "Summary"

echo   Passed : %PASS_COUNT%
echo   Failed : %FAIL_COUNT%
echo   Skipped: %SKIP_COUNT%
echo.

if %OVERALL%==0 (
    echo %GREEN%%BOLD%All checks passed.%RESET%
) else (
    echo %RED%%BOLD%One or more checks failed.%RESET%
)
echo.

:: Clean up temp file
if exist "%TMPOUT%" del "%TMPOUT%"

exit /b %OVERALL%

:: ════════════════════════════════════════════════════════════════════════════
:: Subroutines
:: ════════════════════════════════════════════════════════════════════════════

:header
echo.
echo %CYAN%%BOLD%===========================================%RESET%
echo %CYAN%%BOLD%  %~1%RESET%
echo %CYAN%%BOLD%===========================================%RESET%
goto :eof

:info
echo %CYAN%^>%RESET% %~1
goto :eof

:record_pass
set /a PASS_COUNT+=1
echo   %GREEN%PASS%RESET%  %~1
goto :eof

:record_fail
set /a FAIL_COUNT+=1
set OVERALL=1
echo   %RED%FAIL%RESET%  %~1
if not "%~2"=="" echo        %RED%%~2%RESET%
goto :eof

:record_skip
set /a SKIP_COUNT+=1
echo   %YELLOW%SKIP%RESET%  %~1 (tool not found)
goto :eof
