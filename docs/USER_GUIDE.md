# User guide

NetTracker displays live network statistics in a small floating Windows bar. The latest published release as of this documentation update is v1.1.0. The current main branch includes unreleased reliability changes; this guide identifies differences where relevant.

## Read the bar

| Indicator | Meaning |
| --- | --- |
| DOWN | Estimated receive throughput, in KB/s or MB/s (development builds also use GB/s). |
| UP | Estimated transmit throughput in bytes per second, scaled for display. |
| PING | ICMP round-trip latency to 8.8.8.8, not a general internet availability test. |
| CONN | Connection count; main counts established TCP connections, while v1.1.0 counts all returned sockets. |
| TOTAL ↓ / TOTAL ↑ | Data received/sent since the current process began measuring; not monthly or ISP billing totals. |

Units use powers of 1024 despite the compact KB/MB/GB labels. Network adapter counters can include local, VPN and virtual-interface traffic; overlapping interfaces can count the same traffic more than once. This is not a speed test or per-application traffic meter. A dash in development builds means a reading is unavailable or not yet loaded.

## Settings

Click the gear button. The display toggles control which indicators appear. Choose Glassmorphism, Tokyo Night, Iron Man or Pac-Man; adjust opacity between 30% and 100%; choose a 0.5, 1 or 2 second throughput refresh interval.

By default, download, upload and ping are shown, Glassmorphism is selected, opacity is 90%, and the refresh interval is 1 second. Main samples optional ping and established TCP count separately (2 and 5 second target intervals) and does not request them when disabled. Older binaries collect metrics differently.

Main includes a scrollable settings panel and applies opacity to the bar separately from the panel. Some settings may be clipped in v1.1.0. Use the close button to return to the compact bar, or the power button to quit. The startup toggle registers the current executable to start at sign-in; Windows may disable it separately.

## Position and persistence

Drag the bar away from the taskbar if it is obscured. Window position restoration and reliable recovery after monitor changes are not yet implemented. Settings such as theme and visible stats are saved locally when storage is available; session totals reset on a new process. Launching a second copy normally exits instead of opening another bar.

For installation, removal or startup instructions see [installation](INSTALLATION.md). For unexpected behavior see [troubleshooting](TROUBLESHOOTING.md).
