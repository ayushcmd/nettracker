# Contributing to NetTracker

Thank you for helping improve this lightweight Windows network monitor. Documentation, reproducible bug reports, accessibility feedback, tests and focused code changes are all welcome.

## Before starting

- Read the [Code of Conduct](CODE_OF_CONDUCT.md).
- Search [open and closed issues](https://github.com/ayushcmd/nettracker/issues?q=is%3Aissue) and [pull requests](https://github.com/ayushcmd/nettracker/pulls).
- For larger changes, open a feature proposal first. For vulnerabilities, follow the [security policy](SECURITY.md), not a public issue.
- Read the [development guide](../docs/DEVELOPMENT.md) and [architecture overview](../docs/ARCHITECTURE.md).

## Development workflow

1. Fork the repository if you do not have write access. Clone your fork and create a focused branch from current main (for example, fix/startup-toggle or docs/setup-guide).
2. Set up the Windows development environment using the development guide.
3. Make a small, self-contained change. Keep unrelated refactors, dependency upgrades and formatting changes separate.
4. Add or update regression tests for behavior changes. Run the applicable automated and manual checks in the [testing guide](../docs/TESTING.md).
5. Commit with a concise, descriptive message (for example, fix: handle counter resets).
6. Open a pull request against main. Explain the problem, solution, testing actually performed, limitations and linked issues. Include before/after screenshots for UI changes.

## Coding conventions

- Go: format modified Go files with gofmt, propagate errors where callers need them, synchronize shared state and avoid blocking throughput sampling on slower metrics.
- React: use small components and hooks with proper effect cleanup, keyboard-operable controls and clear unavailable states.
- Windows: use named Win32 flags, check return values, preserve window geometry and avoid unnecessary subprocesses.
- Keep the bar compact and the app lightweight; measure resource use when introducing persistent background work.
- Do not commit compiled executables, frontend build output, dependencies, credentials, personal logs or unrelated machine-specific files.
- Regenerate Wails bindings when changing exported Go methods and keep generated files consistent with the code.
- Update documentation when behavior, configuration or build steps change.

## Reviews and licensing

Maintainers review changes for correctness, security, maintainability and compatibility. A passing build alone is not proof of desktop correctness. Be responsive to feedback; review time depends on maintainer availability.

By submitting a contribution, you agree to license your contribution under the repository's [MIT License](../LICENSE). Only contribute material you have the right to submit; retain required third-party notices. This is not a separate contributor license agreement.

See [governance](../docs/GOVERNANCE.md) for decision-making and [support](SUPPORT.md) for help.
