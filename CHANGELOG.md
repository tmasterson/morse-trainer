# Changelog

All notable changes to Morse Trainer are documented here.

## [0.1.6] - 2026-12-15

- Display the selected QSO while it is being played.
- Persist the WPM setting in the platform user configuration directory.
- Add Debian and RPM package generation to Linux releases.
- Add optional pause, cancellation, and pause/resume controls to QSO practice.
- Add a mockable audio interface and simulation-screen UI tests.
- Add cross-platform configuration, domain, audio, QSO loading, and Linux packaging tests.
- Made it so the arch packaging script will have a current sha256som.
- Changed the learn and test functions so that when you finish with a group it returns you to the grup selection list instead of the main menu.

## [0.1.5] - 2026-12-09

- Rewrote the trainer in Go with a portable terminal UI.
- Added Morse learning, code testing, QSO listening, and QSO copying workflows.
- Added Linux and Windows release archives.
- Added Linux and Windows installation scripts.
- Removed the legacy Python implementation from the development branch.
