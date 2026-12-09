# Cross-platform curses rewrite plan

## Problem and proposed approach

Rewrite the Morse trainer as a maintainable terminal user interface that runs on Linux, Windows, and macOS while preserving the current workflows:

- Learn Morse characters in progressive groups.
- Test Morse-code knowledge.
- Listen to randomly selected QSOs.
- Practice copying QSOs.
- Generate and play Morse audio at a configurable speed.

The current implementation is a Python curses prototype. It mixes UI, training state, QSO parsing, Morse timing, and audio playback in one module; uses NumPy and SoundDevice synchronously; hard-codes an audio device index; has no meaningful automated tests; and contains several correctness/portability hazards (for example, inconsistent response types and a menu branch comparing an integer to a string).

The implementation should separate:

1. A pure domain layer for Morse symbols, group generation, training sessions, scoring, QSO parsing, and timing calculations.
2. An audio layer with a portable backend and explicit error reporting/fallback behavior.
3. A terminal UI layer with keyboard navigation, resizing safeguards, input editing, and platform-specific terminal setup isolated behind a small adapter.
4. Application configuration, packaged data, logging, and executable/build documentation.

### Language evaluation

The initial recommendation was **Python**, because the existing code and domain are already Python, the workload is low-throughput and mostly I/O/audio-bound, and Python's standard-library curses support plus mature cross-platform terminal/audio options minimize rewrite complexity. The main portability issue would have been Windows curses support.

**Go** is a viable second choice: it produces simple standalone binaries and has good concurrency and performance characteristics, but it requires a larger rewrite and selecting/maintaining separate terminal and audio libraries. It is attractive if distributing dependency-light binaries is the primary goal.

**Rust** offers the strongest static guarantees and excellent performance, but the project's computational needs do not justify its higher implementation complexity and longer iteration cost. It becomes preferable only if the scope expands toward a larger application, embedded audio engine, or strict single-binary distribution requirements.

The requested direction is now **Go**. The plan should therefore target a Go implementation with a curses-style terminal library that explicitly supports Linux, Windows, and macOS, plus a portable audio library. Go's standalone binaries and straightforward concurrency are useful here, but the dependency choices must be validated before implementation because Go does not provide portable curses/audio support in its standard library. The domain/UI/audio boundaries should remain clean so the performance is comfortably sufficient and future ports remain feasible.

## Todos

1. Confirm product and portability requirements before implementation.
2. Define the architecture and choose/validate cross-platform terminal and audio dependencies.
3. Extract and test the pure Morse/training/QSO domain behavior.
4. Implement the cross-platform curses/TUI application shell and screens.
5. Implement portable audio generation/playback and configuration.
6. Package bundled data and executable entry points for Linux, Windows, and macOS.
7. Add focused tests and platform-oriented validation/documentation.

## Open decisions to confirm

- Whether the Go terminal library must be a literal curses binding or whether a portable curses-style TUI library is acceptable.
- Whether the existing Morse character set and 20 WPM default should remain the defaults while WPM/audio/device settings are configurable.

## Notes and constraints

- The Go rewrite scaffold is implemented in `cmd/morse-trainer`, `internal/domain`, `internal/audio`, and `internal/ui`.
- Domain tests, `go vet ./...`, and `go build ./cmd/morse-trainer` pass.
- Cross-platform CI passes on Linux, Windows, and macOS; tagged release `v0.1.3` has been published and its release workflow is queued.
- Remaining work includes verifying the generated release assets, hands-on terminal/audio validation on Linux, Windows, and macOS, and review of packaging and UX edge cases.
- The confirmed direction is Go; audio is required, workflows should be preserved while obvious bugs/UX issues are corrected, settings should be configurable, and the bundled QSO data should remain the default while external files are supported.
- A portable curses-style TUI library is preferred over a literal curses binding, provided it delivers equivalent terminal interaction and supports Linux, Windows, and macOS.
- Preserve the existing repository's bundled `morse-qso.txt` data unless scope changes.
- Avoid hard-coded audio device indices; discover/select the default device or expose an explicit setting.
- Keep timing and scoring deterministic and testable without requiring a terminal or audio hardware.
- Validate terminal resizing, Unicode/ASCII assumptions, keyboard controls, missing/empty QSO data, and audio initialization failures.
