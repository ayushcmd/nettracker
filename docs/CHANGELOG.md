# Changelog

Notable user-facing changes are recorded here. Published release entries follow the repository's release notes. Unreleased changes describe source changes, not guaranteed behavior in a shipped binary.

## Unreleased

Changes merged into main after v1.1.0:

- Replaced the recurring Win32 callback/topmost loop with Wails topmost state and a one-time window style operation.
- Added reset-safe per-interface network sampling and serialized counter updates.
- Separated throughput, optional ping and established TCP connection polling.
- Improved startup registration error handling, path quoting and registration validation.
- Added scrollable settings, measured bar width, accessible switches and local settings validation.
- Added sampler regression tests and a Windows CI build workflow.

These changes have not been declared a published v1.2.0 release in this changelog. See [PR #3](https://github.com/ayushcmd/nettracker/pull/3) and [issue #2](https://github.com/ayushcmd/nettracker/issues/2) for scope and verification.

## [v1.1.0](https://github.com/ayushcmd/nettracker/releases/tag/v1.1.0) — 2026-04-13

Release notes reported a startup toggle, always-on-top improvements, reduced terminal flashes, a total-data-usage underflow fix and settings resize improvements. Subsequent audit identified remaining defects; see issue #2.

## [v1.0.0](https://github.com/ayushcmd/nettracker/releases/tag/v1.0.0) — 2026-04-13

Initial portable Windows release of the lightweight always-on-top network speed monitor.

See [Releases](https://github.com/ayushcmd/nettracker/releases) for downloadable binaries and authoritative published release notes.
