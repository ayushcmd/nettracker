# NetTracker

A lightweight, always-on-top network monitor for Windows. NetTracker sits as a compact, transparent desktop bar showing real-time download and upload activity, latency and other network statistics.

![NetTracker preview](public/preview.png)

[Download the latest release](https://github.com/ayushcmd/nettracker/releases/latest) · [Installation](docs/INSTALLATION.md) · [Report a bug](https://github.com/ayushcmd/nettracker/issues/new/choose)

## Features

- Live download/upload speed and session data usage
- ICMP latency to 8.8.8.8 and connection count
- Four themes: Glassmorphism, Tokyo Night, Iron Man and Pac-Man
- Draggable, frameless, always-on-top bar designed to stay out of the taskbar
- Configurable display indicators, refresh interval (0.5s, 1s, 2s) and opacity
- Locally saved display settings, single-instance enforcement and optional start with Windows

The current source branch contains unreleased stability changes, including established TCP connection counting, separate optional polling and safer network counter calculations. Published releases may behave differently. See the [changelog](docs/CHANGELOG.md).

## Download and use

Download [nettracker.exe](https://github.com/ayushcmd/nettracker/releases/latest/download/nettracker.exe) from the official release page. The published v1.1.0 executable is portable; no installer is required.

Windows 10/11 and the Microsoft Edge WebView2 Runtime are required. Use a stable folder if enabling startup. Verify the origin and any available signatures or checksums before running an executable. See the [installation guide](docs/INSTALLATION.md) for prerequisites, security warnings, updates and removal.

Double-click the EXE, drag the bar to a convenient position, and click the gear icon to open settings. Use the power button in settings to quit. If the taskbar obscures the bar, place it higher on the desktop.

## Documentation

| For users | For developers |
| --- | --- |
| [Installation and removal](docs/INSTALLATION.md) | [Architecture](docs/ARCHITECTURE.md) |
| [User guide](docs/USER_GUIDE.md) | [Development setup](docs/DEVELOPMENT.md) |
| [Troubleshooting](docs/TROUBLESHOOTING.md) | [Testing and verification](docs/TESTING.md) |
| [Privacy and local data](docs/PRIVACY.md) | [Changelog](docs/CHANGELOG.md) |
| [Accessibility](.github/ACCESSIBILITY.md) | [Roadmap](docs/ROADMAP.md) |
| [Support](.github/SUPPORT.md) | [Governance](docs/GOVERNANCE.md) |

## Build from source

Use Windows, Git, a Go toolchain compatible with go.mod, Node.js 22 (recommended to match CI), WebView2 and Wails v2.12.0.

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
wails doctor
git clone https://github.com/ayushcmd/nettracker.git
cd nettracker
wails dev
```

Production build:

```powershell
wails build -platform windows/amd64
```

Output: build/bin/nettracker.exe. For test commands, generated bindings and release preparation, see [Development](docs/DEVELOPMENT.md) and [Testing](docs/TESTING.md).

## Technology and structure

Go, Wails v2, React 18, Vite and gopsutil v3, with Windows-native integration and CSS styling.

```text
nettracker/
├── .github/          Community policies, issue/PR templates and CI
├── docs/             User and developer documentation
├── build/            Platform build resources
├── frontend/         React UI and Wails bindings
├── public/           Repository preview assets
├── app.go            Backend and Windows integration
├── main.go           Wails entry point
├── sampler.go        Network counter calculations
├── sampler_test.go   Sampler regression tests
├── wails.json        Build configuration
└── LICENSE           MIT license
```

## Community

Contributions are welcome. Read the [contribution guide](.github/CONTRIBUTING.md) and [Contributor Covenant Code of Conduct](.github/CODE_OF_CONDUCT.md). Use [Issues](https://github.com/ayushcmd/nettracker/issues) for bugs and feature suggestions, and follow the [security policy](.github/SECURITY.md) for private vulnerability reports. Please do not publish sensitive information.

## License

NetTracker is distributed under the [MIT License](LICENSE).

Built by [Ayush Raj](https://github.com/ayushcmd).
