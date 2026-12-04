# Troubleshooting

Start by recording the NetTracker release tag or commit, Windows build, architecture, and exact symptom. Compare against [open issues](https://github.com/ayushcmd/nettracker/issues), including the [stability audit](https://github.com/ayushcmd/nettracker/issues/2).

| Symptom | What to check |
| --- | --- |
| EXE does not open | Verify the download, Windows architecture and WebView2 Runtime. Check Task Manager for an existing NetTracker process; duplicate launches exit. |
| Bar is missing but process exists | It may be hidden behind another window/taskbar or outside the current monitor layout. Check connected displays. If necessary, end only the NetTracker process in Task Manager and relaunch; session totals will reset. |
| Bar disappears after extended use | v1.1.0 has a documented callback exhaustion risk. Check issue #2 and use an updated release when published. Capture Windows crash details if available. |
| Settings are cropped or window shrinks | v1.1.0 has known geometry/layout risks. Record DPI scaling, theme and enabled metrics. Main contains layout changes awaiting desktop verification. |
| Ping shows a dash | ICMP to 8.8.8.8 may be blocked, timed out, or parsed unsuccessfully. Other internet services may still work. Do not disable your firewall to make ping work. |
| Speed suddenly spikes | Adapter resets or changes can affect counters. v1.1.0 has an unsigned subtraction defect; main has reset-safe per-interface sampling. |
| Speed differs from an ISP speed test | NetTracker shows current bytes transferred per second, not capacity in bits per second. VPNs and virtual adapters can affect totals. |
| Startup toggle says enabled but app does not start | Verify Windows Startup Apps, whether the executable was moved, and whether the path contains spaces. The older release may report success when registration failed. |
| Settings fail to persist | Confirm you run the same build/user profile and that local WebView2 storage is accessible. Do not delete shared browser data. |
| High CPU or repeated ping processes | Compare refresh intervals and whether optional metrics are visible. Main separates optional polling from throughput; v1.1.0 polls all metrics. |

## Collect a useful diagnostic

For development builds, run the app using the [development guide](DEVELOPMENT.md) and capture relevant terminal output. For a released GUI executable, Windows Event Viewer → Windows Logs → Application may contain crash information; not all failures produce an event.

Record the actual behavior, expected result, reproduction steps, version, refresh interval, monitor layout and whether a VPN or adapter reset was involved. Do not share raw network tables, credentials, private paths or unredacted screenshots.

File a [bug report](https://github.com/ayushcmd/nettracker/issues/new/choose) if these steps do not resolve it. For vulnerabilities follow the [security policy](../.github/SECURITY.md).
