# Copilot instructions

## Build, test, and validation

This repository requires Go 1.24 or newer.

```sh
# Build the executable
go build ./cmd/morse-trainer

# Run all Go tests
go test ./...

# Run one package's tests
go test ./internal/domain

# Run one test by name
go test ./internal/domain -run '^TestTimingForWPM$'

# Static analysis
go vet ./...

# Validate Linux package generation (build the binary first)
go build -o morse-trainer ./cmd/morse-trainer
./scripts/package-linux_test.sh morse-trainer
```

The package validation script uses `dpkg-deb` when available and validates RPM output when `rpm` is installed. Linux builds need ALSA development headers (`libasound2-dev` on Ubuntu/Debian). CI runs the Go tests, `go vet`, the build, and the Linux package test on both Ubuntu and Windows (the package test is Linux-only).

## Architecture

- `cmd/morse-trainer/main.go` is the composition root. It embeds `cmd/morse-trainer/morse-qso.txt`, loads persisted settings, parses CLI flags, initializes audio and `tcell`, and starts the UI.
- `internal/domain` contains the deterministic Morse model: symbol mappings and learning order, WPM timing, group membership, random symbol selection, and blank-line-separated QSO parsing. Keep logic here independent of terminal and audio packages so it remains straightforward to test.
- `internal/audio` renders Morse into 44.1 kHz mono signed 16-bit PCM and plays it through `oto`. `Player.Start` returns a `Playback` interface so the UI can pause, resume, and wait while audio runs asynchronously.
- `internal/config` stores validated JSON settings under the platform user configuration directory (`morse-trainer/settings.json`). WPM validation is shared with the domain timing code; invalid persisted settings are errors rather than silently replaced.
- `internal/ui` owns the `tcell` event loop and terminal screens. It implements the main menu, learning, testing, QSO listening, QSO copying, settings input, resizing safeguards, and keyboard editing. The UI depends on an `Audio` interface, which allows tests to use fake playback without audio hardware.
- `scripts/package-linux.sh` packages one Linux amd64 executable as a Debian package and, when `rpmbuild` is available, an RPM. `packaging/arch/PKGBUILD` consumes the published Linux archive. `.github/workflows/go.yml` is CI; `.github/workflows/release.yml` builds Linux and Windows archives, Linux packages, uploads artifacts, publishes a GitHub release, and updates the Arch checksum.

## Repository-specific conventions

- Keep production code under the existing `cmd` and `internal` boundaries. Prefer pure functions and small interfaces at external boundaries (terminal and audio) so behavior can be tested with simulation screens and fakes.
- Validate every WPM value with `domain.TimingForWPM`; the default is `domain.DefaultWPM` (20). The CLI `-wpm` value overrides the saved setting for that run, while the Settings screen persists a new value.
- QSO files use blank lines to separate QSOs. `domain.ParseQSOs` normalizes CRLF and trims empty blocks; preserve this behavior for bundled and external QSO data.
- The Morse alphabet and progressive training order are defined centrally in `internal/domain`; do not duplicate symbol tables in the UI or audio code.
- Audio errors are surfaced before or during UI operation. Unknown characters are skipped when rendering audio, while invalid WPM and uninitialized playback return errors.
- TUI tests use `tcell.NewSimulationScreen` and fake `Audio`/`Playback` implementations. Preserve these seams when changing interaction logic.
- Configuration files are created with owner-only permissions on Unix (`0600`); preserve validation and secure file handling when changing persistence.
- Release versions passed to Debian packaging must be numeric versions without the leading `v`. Tagged releases derive this from the tag; manual release dispatches use the workflow's `release_tag` input.
- Release artifact globs must match both hyphenated archives and the underscore-form Debian filename (`morse-trainer_<version>_amd64.deb`). Keep packaging output and upload paths synchronized.
- The bundled QSO file is the default data source. The `-qso` flag is for replacing it with an external file, not supplementing it.
