# Changelog

Notable changes to NetTracker, grouped by version. Unreleased changes are not included in the latest published executable.

## Unreleased

### Added

- Per-interface network sampling with regression tests.
- Windows CI workflow for automated tests and portable executable builds.
- Community policies, contribution templates and user/developer documentation.

### Changed

- Separated throughput sampling from ping and established TCP connection polling.
- Reduced optional background work when metrics are hidden.
- Measured bar width from its content and made settings scrollable.
- Improved keyboard access, settings validation and bar opacity behavior.
- Clarified startup registration, network measurement semantics and privacy.
- Simplified the README and documentation navigation.

### Fixed

- Removed the recurring Win32 callback allocation and zero-size window positioning path.
- Guarded network counter subtraction against resets and invalid initial baselines.
- Serialized shared sampling state and prevented overlapping polls per metric.
- Quoted startup executable paths and surfaced registry operation errors.

### Verification

Windows CI passed for the [stability test build](https://github.com/ayushcmd/nettracker/actions/runs/47238036592). Desktop behavior, sign-in startup, multi-monitor handling and extended runtime still require manual Windows testing. See [issue #2](https://github.com/ayushcmd/nettracker/issues/2) and the [testing guide](TESTING.md).

## [1.1.0](https://github.com/ayushcmd/nettracker/releases/tag/v1.1.0) - 2026-04-13

### Added

- Start with Windows toggle in settings.

### Fixed

- Always-on-top behavior.
- Unexpected terminal windows on launch.
- Session total usage underflow.
- Settings window resizing.

These entries reflect the original release notes. Remaining defects identified later are tracked in issue #2.

## [1.0.0](https://github.com/ayushcmd/nettracker/releases/tag/v1.0.0) - 2026-04-13

### Added

- Initial portable Windows release.
- Compact always-on-top bar with download/upload speeds, ping, connection count and session usage.
- Themes, configurable display settings, refresh intervals and opacity.

[All releases](https://github.com/ayushcmd/nettracker/releases)
