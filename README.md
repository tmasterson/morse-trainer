# Morse Trainer

Cross-platform terminal Morse trainer for Linux and Windows.

It supports learning Morse characters in groups, testing code knowledge, listening to randomly selected QSOs, and practicing QSO copy. The default QSO data is embedded in the executable; use `-qso path/to/file.txt` to load another file.

## Build and run

Install Go 1.24 or newer, then:

```sh
go build ./cmd/morse-trainer
./morse-trainer
```

On Windows, run `morse-trainer.exe` from a terminal that supports normal keyboard input. The TUI uses a portable curses-style library rather than a platform-specific curses implementation.

Options:

```text
-wpm 20       Morse speed (words per minute)
-qso FILE     External QSO text file; blank lines separate QSOs
```

Audio output is required. The application uses the operating system's default audio device and reports initialization errors before entering the terminal UI.

Tagged releases produce archives for Linux and Windows through GitHub Actions. Each archive contains the standalone executable with the default QSO data embedded.

## Install

The installers download the latest published release, install the required audio/runtime dependencies, and place `morse-trainer` on the command path. Pass a release tag such as `v0.1.5` to install a specific version.

Linux (amd64):

```sh
curl --fail --location https://raw.githubusercontent.com/tmasterson/morse-trainer/development/scripts/install-linux.sh | bash
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/tmasterson/morse-trainer/development/scripts/install-windows.ps1 -OutFile $env:TEMP\install-morse-trainer.ps1
& $env:TEMP\install-morse-trainer.ps1
```

The Linux installer supports `apt`, `dnf`, `yum`, and `pacman`. Windows installs to `%LOCALAPPDATA%\MorseTrainer` and adds that directory to the per-user `PATH`. Open a new terminal after installation.

The original Python implementation is retained under `legacy/python` for reference but is no longer maintained or supported.

## License

Copyright (c) 2026 Tom Masterson. Licensed under the [MIT License](LICENSE).
