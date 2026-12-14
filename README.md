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

The WPM value is loaded from and saved to the platform's user configuration directory:
`$XDG_CONFIG_HOME/morse-trainer/settings.json` on Linux and the corresponding
per-user configuration directory on Windows. The `-wpm` option overrides the
saved value for the current run.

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

Linux amd64 releases also include packages for Debian/Ubuntu (`.deb`), Fedora/RHEL (`.rpm`), and Arch Linux (`.pkg.tar.zst`). Download the appropriate package from the release, then install it with the package manager so it also installs the required runtime libraries:

```sh
sudo apt install ./morse-trainer_VERSION_amd64.deb
sudo dnf install ./morse-trainer-VERSION-1.x86_64.rpm  # or yum
sudo pacman -U ./morse-trainer-VERSION-1-x86_64.pkg.tar.zst
```

Use the command for your distribution and replace `VERSION` with the downloaded package's version. Arch Linux users can alternatively build the included `packaging/arch/PKGBUILD` with `makepkg -si`.

The original Python implementation is available on the `release-0.1.5` branch for reference but is no longer maintained or supported.

## License

Copyright (c) 2026 Tom Masterson. Licensed under the [MIT License](LICENSE).
