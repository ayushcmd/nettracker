# Architecture

This document describes the current main branch, not necessarily the published v1.1.0 executable.

## Components

```mermaid
flowchart TD
    UI[React bar and settings] --> Poll[usePolling hook]
    Poll --> Bridge[Wails Go bindings]
    Bridge --> Stats[GetNetStats]
    Bridge --> Ping[GetPing]
    Bridge --> Conn[GetConnections]
    UI --> Storage[WebView local storage]
    UI --> Bridge
    Stats --> Sampler[Counter sampler]
    Sampler --> OS[Windows adapter counters]
    Ping --> ICMP[Windows ping process]
    Conn --> Sockets[Windows TCP connection table]
    Bridge --> Startup[Current-user Run registry entry]
```

| Source | Responsibility |
| --- | --- |
| [main.go](../main.go) | Wails options, embedded frontend, single-instance check and lifecycle hooks. |
| [app.go](../app.go) | Windows integration, network reads, formatting, ping, TCP count and startup registration. |
| [sampler.go](../sampler.go) | Per-interface baselines, reset-safe deltas and cumulative session counters. |
| [sampler_test.go](../sampler_test.go) | Table-driven sampler regression tests. |
| [App.jsx](../frontend/src/App.jsx) | UI settings state, bar size measurement and metric rendering. |
| [usePolling.js](../frontend/src/usePolling.js) | Independent asynchronous polling, one in-flight request per hook and effect cleanup. |
| [SettingsPanel.jsx](../frontend/src/components/SettingsPanel.jsx) | Settings UI and startup registration operations. |
| [themes.js](../frontend/src/themes.js) / [App.css](../frontend/src/App.css) | Presentation, themes, settings scrolling and controls. |
| [wails.json](../wails.json) | Wails build configuration. |

## Measurement model

The backend reads per-interface counters with gopsutil. Each valid sample compares interfaces present in consecutive samples, ignores decreased counters and divides accumulated byte deltas by elapsed seconds. First samples establish a baseline. Failed reads leave existing totals intact. A mutex serializes throughput sampling.

This avoids unsigned subtraction wraparound but is still an estimate: interface identity is based on names, removed interfaces can lose an interval, and VPN/virtual interfaces may double-count traffic. No per-process attribution or billing accuracy is promised.

Throughput uses the selected refresh interval. Ping is requested every two seconds and TCP count every five seconds when enabled. The current ping implementation uses a bounded subprocess and output parsing; complete locale independence is not established.

## Window and state

Wails controls topmost state and exposes the native window sizing runtime. The DOM-ready callback applies a taskbar-related window style once. The UI measures the content width and requests a suitable window size. There is no continuous topmost enforcement loop on main.

Display preferences are stored as nettracker_settings in WebView localStorage. The startup registration is separate, under the current user's Windows Run key. Session counters exist only in process memory.

The project uses Go, Wails v2.12.0, React 18, Vite 3 and gopsutil v3. Windows APIs make the desktop app Windows-specific. Keep exported Go bindings consistent with the frontend. See [development](DEVELOPMENT.md) and [testing](TESTING.md).
