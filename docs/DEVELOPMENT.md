# Development

Use a Windows development machine for the complete Wails desktop application. Native Win32 calls and registry imports mean a normal Linux/macOS build is not supported by this source.

## Tools

- Git
- Go toolchain satisfying [go.mod](../go.mod) and the minimum required by its dependencies. The main module declares Go 1.25.0; use a compatible newer toolchain if required.
- Node.js 22 recommended (the current CI version) and npm.
- WebView2 Runtime.
- Wails v2.12.0 CLI, matching the Go dependency.

Run in PowerShell:

```powershell
go version
node --version
npm --version
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
wails doctor
git clone https://github.com/ayushcmd/nettracker.git
cd nettracker
wails dev
```

If wails is not recognized, ensure Go's executable install directory is on PATH. Review wails doctor output for Windows prerequisites.

## Build and test

```powershell
cd frontend
npm ci
npm run build
cd ..
go test -v ./...
wails build -platform windows/amd64
```

The frontend build creates the embedded dist directory required by main.go. The default executable output is build/bin/nettracker.exe. The [Windows workflow](../.github/workflows/windows.yml) uses these checks and publishes a test artifact when successful; it does not publish a stable release.

Format changed Go files with gofmt. For quick sampler-only checks on a compatible Go toolchain, run:

```powershell
go test -v sampler.go sampler_test.go
```

This does not test Wails or Windows integration. Use the [testing guide](TESTING.md) for desktop checks.

## Change the application

- Network measurement: app.go and sampler.go; add regression tests in sampler_test.go.
- UI: frontend/src; preserve effect cleanup and settings compatibility.
- Windows startup and window integration: app.go and main.go; test on Windows.
- Wails bindings: regenerate with the Wails CLI when signatures change; do not treat generated files as the source of truth.
- Build metadata: wails.json; coordinate version changes with the release tag and changelog.

Keep changes focused. For dependency changes, update the corresponding lockfiles and review security/compatibility impact. See [contributing](../.github/CONTRIBUTING.md).

## Release preparation

Run CI and the manual verification matrix, review the unresolved release blockers, update version metadata and changelog, and build the intended architecture. Record checksums for the final artifacts if available and attach release notes. Publishing a release and signing the executable are maintainer actions, not automatic consequences of a successful build.
