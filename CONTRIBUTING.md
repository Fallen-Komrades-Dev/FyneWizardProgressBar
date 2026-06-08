# Contributing to wizardprogressbar

Thank you for your interest in contributing! This document describes the
process for reporting issues, proposing changes, and submitting pull requests.

---

## Reporting Issues

Before opening an issue please search existing issues to avoid duplicates.

When reporting a bug please include:

- Go version (`go version`)
- Fyne version (from `go.mod`)
- Operating system and version
- A minimal reproducible example
- The full error output or unexpected behaviour description

---

## Development Setup

### Prerequisites

- Go 1.21 or later
- A C compiler (GCC / Clang)
- Platform graphics libraries

**Linux (Debian / Ubuntu)**

```bash
sudo apt-get install gcc libgl1-mesa-dev xorg-dev \
  libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev
```

**macOS** — Xcode Command Line Tools:

```bash
xcode-select --install
```

**Windows** — [TDM-GCC](https://jmeubank.github.io/tdm-gcc/) or MSYS2 MinGW.

### Clone and build

```bash
git clone https://github.com/Fallen-Komrades-Dev/FyneWizardProgressBar
cd wizardprogressbar
make build
```

---

## Makefile Targets

Run `make help` to see all targets.

| Target | Description |
|---|---|
| `make build` | Build all packages |
| `make test` | Run tests with race detector |
| `make lint` | Run golangci-lint |
| `make check` | Full pre-commit check — matches CI exactly |
| `make demo` | Run the demo application |
| `make fmt` | Format all source files |
| `make fmt-check` | Check formatting without modifying files |
| `make tidy` | Run go mod tidy |
| `make install-lint` | Install the pinned golangci-lint version |
| `make clean` | Remove build artefacts and test cache |

The `make check` target runs `fmt-check`, `build`, `test`, and `lint` in
sequence — the same steps CI runs. Run it before every push.

---

## Running Tests

```bash
make test
# or directly
go test -v -race ./...
```

---

## Code Style

- All code must be formatted with `gofmt` before committing (`make fmt`).
- Exported types, functions, and methods require GoDoc comments whose first
  sentence begins with the item name.
- File-level sections use 75-character `// ---` banners.
- No direct dependencies may be added to `go.mod` without discussion.

---

## Package Layout

```
wizardprogressbar/
├── doc.go        — package documentation
├── step.go       — Step, StepState types
├── colors.go     — resolvedColors, colour-resolution helpers
├── widget.go     — Bar struct, constructor, public API
├── renderer.go   — barRenderer
├── wizard_test.go
└── cmd/demo/
    └── main.go   — runnable demo application
```

Each file has a single, clearly named responsibility. Keep it that way.

---

## Pull Request Process

1. Fork the repository and create a feature branch from `main`.
2. Write tests covering the new behaviour.
3. Run `make check` to confirm everything passes locally.
4. Open a pull request with a clear description of the change and why it is
   needed.
5. A maintainer will review and may request changes before merging.

---

## Licence

By contributing you agree that your contributions will be licensed under the
MIT Licence that covers this project.
