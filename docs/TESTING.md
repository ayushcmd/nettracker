# Testing and verification

Automated checks are useful but not sufficient for a transparent, always-on-top Windows application.

## Automated tests

Build the frontend before full Go tests because main.go embeds frontend/dist.

```powershell
cd frontend
npm ci
npm run build
cd ..
go test -v ./...
wails build -platform windows/amd64
```

The sampler-specific tests in sampler_test.go cover baseline, normal traffic, equal timestamps, reset/adapter addition, adapter removal, unchanged counters and an interval spanning a read failure. Run go test -v sampler.go sampler_test.go to isolate this logic. This does not exercise registry, GUI, ping or the Wails bridge.

The Windows GitHub Actions workflow builds the frontend, runs Go tests, builds a portable EXE and uploads a test artifact on success. Check [Actions](https://github.com/ayushcmd/nettracker/actions) for actual results. Do not infer a passing result from this document.

## Manual Windows matrix

| Scenario | Expected behavior |
| --- | --- |
| Fresh Windows user profile; WebView2 present | Bar launches without an unexpected console window. |
| Missing WebView2 | Failure or prerequisite is understandable; installation guide applies. |
| Repeated settings open/close, all visible stats, four themes | No geometry collapse or inaccessible controls. |
| 100%, 125%, 150% display scaling | Readable values, reachable buttons and settings scrolling. |
| Drag near monitor edges, disconnect secondary display | Bar and settings remain recoverable; record existing limitations. |
| Refresh 0.5/1/2 seconds, slow ping | Throughput remains responsive; no overlapping requests per metric. |
| Controlled network transfer | Reasonable receive/send rates and monotonic session totals. |
| Wi-Fi/VPN reconnect, adapter reset, sleep/resume | No unsigned overflow spikes or historical data injected at first sample. |
| ICMP blocked, network disconnected, non-English Windows | Unavailable ping is safe and does not imply all internet services are down. |
| Toggle startup, sign out/in, disable again | Registration and actual launch verified, including paths with spaces and simulated failure. |
| Duplicate launch and normal exit | One process; no lingering work after exit. |
| Keyboard navigation and screen reader | Named controls, visible focus, meaningful switch states; document barriers. |
| Eight-hour soak with periodic UI interaction | No crash, callback exhaustion, unexpected resize or material resource growth. |

Use a test machine or VM and a non-sensitive network. Do not change organizational firewall settings or create unsafe registry permissions just to test a failure; use mocks where possible.

## Record results

For each test record commit/tag, build source, Windows build, architecture, scaling, network setup, date, commands, pass/fail/skipped, and relevant sanitized logs. Include CPU/memory measurements for performance work. Do not mark unexecuted tests as passing. See [issue #2](https://github.com/ayushcmd/nettracker/issues/2) for the current stability acceptance criteria.
