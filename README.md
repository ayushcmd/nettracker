# NetTracker

A lightweight, always-on-top network monitor for Windows. View live network activity in a compact, transparent desktop bar.

![NetTracker preview](public/preview.png)

[Download](https://github.com/ayushcmd/nettracker/releases/latest) | [User guide](docs/USER_GUIDE.md) | [Changelog](docs/CHANGELOG.md) | [Report an issue](https://github.com/ayushcmd/nettracker/issues/new/choose)

## Features

- Live download and upload speeds, latency and connection count.
- Session data usage for received and sent traffic.
- Draggable, frameless bar with four themes and adjustable opacity.
- Configurable visible metrics and refresh interval.
- Locally saved preferences and optional startup with Windows.

## Installation

Download [nettracker.exe](https://github.com/ayushcmd/nettracker/releases/latest/download/nettracker.exe) and run it. The latest published release is **v1.1.0**; it is a portable executable, not an installer.

Requires Windows 10 or 11 (x64 build) and the [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/). Verify the source of the download before running it. Keep the executable in a stable folder if enabling startup.

Drag the bar to reposition it. Open settings using the gear button and quit using the power button in settings.

The development branch includes additional stability fixes that are not yet in a published release. A [Windows test build](https://github.com/ayushcmd/nettracker/actions/runs/47238036592) passed CI; desktop verification remains pending.

## Development

Built with Go, Wails v2, React 18, Vite and gopsutil. Use Windows, Git, a Go toolchain compatible with go.mod, Node.js 22 and WebView2.

```powershell
git clone https://github.com/ayushcmd/nettracker.git
cd nettracker
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
wails doctor
wails dev
```

Build the portable executable:

```powershell
wails build -platform windows/amd64
```

Output: `build/bin/nettracker.exe`.

## Project structure

```text
nettracker/
├── .github/             Community policies, templates and CI
├── docs/                Project documentation
├── build/               Platform build resources
├── frontend/
│   ├── src/             React components, styles and polling
│   └── wailsjs/         Generated Go bindings
├── public/
│   └── preview.png      Application preview
├── app.go               Network metrics and Windows integration
├── main.go              Application entry point
├── sampler.go           Network counter calculations
├── sampler_test.go      Sampler regression tests
├── go.mod               Go dependencies
├── wails.json           Build configuration
├── README.md
└── LICENSE
```

## Documentation

| Users | Developers |
| --- | --- |
| [Installation](docs/INSTALLATION.md) | [Architecture](docs/ARCHITECTURE.md) |
| [User guide](docs/USER_GUIDE.md) | [Development](docs/DEVELOPMENT.md) |
| [Troubleshooting](docs/TROUBLESHOOTING.md) | [Testing](docs/TESTING.md) |
| [Privacy](docs/PRIVACY.md) | [Roadmap](docs/ROADMAP.md) |
| [Accessibility](.github/ACCESSIBILITY.md) | [Changelog](docs/CHANGELOG.md) |
| [Support](.github/SUPPORT.md) | [Governance](docs/GOVERNANCE.md) |

## Contributing

See the [contribution guide](.github/CONTRIBUTING.md) and [Code of Conduct](.github/CODE_OF_CONDUCT.md). For private vulnerability reporting, follow the [security policy](.github/SECURITY.md).

## License

[MIT](LICENSE) — Copyright (c) 2026 Ayush Raj.
