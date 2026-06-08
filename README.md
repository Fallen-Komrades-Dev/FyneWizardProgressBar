# wizardprogressbar

A horizontal wizard progress tracker as a native [Fyne v2](https://fyne.io) widget.

Built entirely from Fyne canvas primitives — no HTML, SVG, raster images, or
external rendering dependencies.

---

## Features

- Equally-distributed steps with circular nodes and text labels.
- Four step states: Unvisited, Visited, Current, Disabled.
- Connector lines drawn dot-centre to dot-centre; gaps appear around disabled
  steps. Multiple disabled steps produce independent gaps.
- Line activation: a connector shows the active colour only when both endpoints
  have been reached.
- Re-enabling a step keeps the incoming line inactive until the user navigates
  through it.
- Full Fyne theme integration (named colour API, light/dark/custom themes).
- Configurable dot diameter and line thickness per instance.
- Zero heap allocations during `Refresh`.
- `make check` pre-commit gate matching CI.

---

## Quick Start

```go
import wpb "github.com/Fallen-Komrades-Dev/FyneWizardProgressBar"

bar := wpb.New([]wpb.Step{
    {Label: "Login"},
    {Label: "Details"},
    {Label: "Confirm"},
    {Label: "Finish"},
}, 0, 0) // 0 = use default dot diameter (24) and line thickness (4)

// Advance one step
bar.Steps[0].State = wpb.StepVisited
bar.Steps[1].State = wpb.StepCurrent
bar.Refresh()

// Disable a step
bar.DisableStep(2)

// Re-enable it
bar.EnableStep(2)

// Toggle
bar.ToggleStep(2)
```

Add `bar` to any Fyne container or window.

---

## Running the Demo

```bash
git clone https://github.com/Fallen-Komrades-Dev/FyneWizardProgressBar
cd FyneWizardProgressBar
go mod tidy
make demo
# or: go run ./cmd/demo
```

---

## Package Layout

```
FyneWizardProgressBar/
├── .gitignore              — Git ignore rules for build artifacts and local files
├── .golangci.yml           — golangci-lint configuration
├── AUTHORS                 — project authors and contributors
├── CHANGELOG.md            — project release history and notable changes
├── check.bat               — Windows helper script to run build, tests, and linting
├── check.sh                — Unix helper script to run build, tests, and linting
├── colors.go               — colour-resolution helpers
├── CONTRIBUTING.md         — contribution guidelines and development workflow
├── doc.go                  — package documentation
├── go.mod                  — Go module definition and dependency requirements
├── LICENSE                 — project licensing terms
├── Makefile                — common development, build, test, and release tasks
├── README.md               — project overview, installation, usage, and examples
├── renderer.go             — barRenderer (canvas objects, layout, refresh)
├── SECURITY.md             — security policy and vulnerability reporting process
├── step.go                 — Step and StepState definitions
├── widget.go               — Bar widget, constructor, and public API
├── wizard_test.go          — unit and integration tests for widget behaviour
│
├── .github
│   └── workflows
│       └── platform_tests.yml
│                          — GitHub Actions CI workflow for testing and linting
│
└── cmd
    └── demo
        └── main.go        — interactive demo application```

---

## API Reference

### Types

```go
type StepState int   // StepUnvisited | StepVisited | StepCurrent | StepDisabled
type Step struct { Label string; State StepState }
```

### Constructor

```go
func New(steps []Step, dotDiameter, lineThickness float32) *Bar
```

Pass `0` for either geometry parameter to accept the default (24 and 4).

### Bar fields

| Field | Default | Description |
|---|---|---|
| `DotDiameter` | 24 | Circle diameter in logical pixels |
| `LineThickness` | 4 | Connector height in logical pixels |
| `TextSize` | 12 | Label font size |
| `Padding` | 8 | Extra horizontal space per step column |
| `TopPadding` | 12 | Space above the dot row |
| `UseThemeColors` | true | When true, colour fields below are ignored |
| `ActiveColor` | — | Override for visited/current colour |
| `InactiveColor` | — | Override for unvisited colour |
| `DisabledColor` | — | Override for disabled colour |
| `TextColor` | — | Override for visited label colour |

### Methods

```go
func (b *Bar) SetSteps(steps []Step)
func (b *Bar) DisableStep(index int)
func (b *Bar) EnableStep(index int)
func (b *Bar) ToggleStep(index int)
```

---

## State → Colour Mapping

| State | Dot | Outgoing line | Label |
|---|---|---|---|
| `StepVisited` | Primary | Primary (if next is Visited/Current) | Foreground |
| `StepCurrent` | Primary | Inactive (next not yet reached) | Primary |
| `StepUnvisited` | Placeholder | Placeholder | Placeholder |
| `StepDisabled` | Disabled | Hidden (gap) | Disabled |

---

## Development

```bash
make build      # build all packages
make test       # run tests with race detector
make lint       # run golangci-lint
make check      # full pre-commit gate (fmt + build + test + lint)
make demo       # run the demo
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for setup instructions and code style
guidelines.

---

## Licence

BSD-3 — see [LICENSE](LICENSE).
