# Roadmap

The roadmap communicates priorities, not guaranteed dates or commitments. Track current work in [Issues](https://github.com/ayushcmd/nettracker/issues) and [Pull requests](https://github.com/ayushcmd/nettracker/pulls).

## Near term: stability release (proposed v1.2.0)

[Issue #2](https://github.com/ayushcmd/nettracker/issues/2) records the reliability audit. Initial implementation changes are on main; runtime verification remains a release requirement.

| Priority | Work | Status |
| --- | --- | --- |
| P0 | Callback lifetime, Win32 resizing and safe counters | Implementation merged; Windows verification needed |
| P1 | Polling, shared state, startup and settings layout | Implementation merged; regression testing needed |
| P2 | Window position persistence, monitor recovery and duplicate launch recovery | Proposed / incomplete |
| P2 | Locale-independent latency, stale state clarity and resource measurement | Partial improvement; follow-up needed |
| P2 | Installer cleanup if an installer is shipped, version metadata, checksums and release preparation | Pending / conditional |

Before release, confirm Windows CI and manual tests, close or explicitly defer outstanding acceptance criteria, and update version metadata.

## Possible future enhancements

- More reliable keyboard-only positioning and recovery.
- Improved monitor-aware window placement.
- Configurable latency target and clearer network-interface selection.
- Better measurement/error semantics and optional diagnostic logging.
- Signed builds if practical for the project.

These are proposals, not shipped features. New ideas should explain user benefit, performance cost, privacy impact and testing plan. See [contributing](../.github/CONTRIBUTING.md).
