# Privacy and local data

This technical privacy note describes the reviewed source on main. It is not an audit of every dependency or a guarantee about every distributed binary. Older releases differ in polling behavior.

## What NetTracker processes

| Data | Purpose and location |
| --- | --- |
| Network adapter byte counters | Read locally from the operating system to estimate transfer rates and session totals. |
| TCP connection table | Read locally through gopsutil when the connection metric is enabled on main; the UI shows the count of established TCP connections. |
| Local IPv4 address | An exported GetLocalIP method exists; the current UI does not call it or display the address. |
| Session counters | Held in process memory and reset when the app starts again. |
| Display settings | Stored in WebView localStorage under nettracker_settings (theme, opacity, visible indicators and refresh interval). |
| Startup registration | Optional current-user Windows Run registry value containing the executable path. |
| Ping request | ICMP echo request to 8.8.8.8 (Google Public DNS IP address) when enabled on main. |

The reviewed application code does not implement account sign-in, a telemetry uploader, packet capture, an application analytics backend or cloud sync. This observation does not cover operating-system, WebView2, third-party dependency or external service behavior.

## Network communication

Ping is an external network request, not a DNS lookup. The destination and network intermediaries can observe the source IP and timing associated with the request. Ping can be disabled in Settings → Display on main, which stops new optional polling requests after any current request completes. In v1.1.0, hiding the indicator does not stop backend ping collection. Blocking ICMP can affect readings without preventing other internet access.

## Local retention and removal

Display preferences persist locally where storage works. Session counters are not intended to be written as a historical traffic log. Disabling startup removes the application's own registration when the operation succeeds. Removing the portable EXE may leave local WebView data or a startup entry behind. Follow [installation and removal](INSTALLATION.md); do not delete shared WebView runtime data.

## Reports and third parties

GitHub hosts project downloads, issues and contributions under its own policies. Microsoft distributes WebView2. Avoid publishing private network data, IP addresses, credentials, or identifying logs in issues. Report privacy vulnerabilities through the [security policy](../.github/SECURITY.md).

Review [app.go](../app.go), [App.jsx](../frontend/src/App.jsx) and [usePolling.js](../frontend/src/usePolling.js) for the implementation. Update this note when introducing data collection, external requests, persistence or new dependencies that materially change privacy.
