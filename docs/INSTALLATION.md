# Installation and removal

[Back to README](../README.md) · [User guide](USER_GUIDE.md) · [Troubleshooting](TROUBLESHOOTING.md)

## Requirements

- Windows 10 or Windows 11. The documented build target is Windows amd64 (x64); other architectures are not verified here.
- Microsoft Edge WebView2 Runtime, which Wails uses to display the interface. If it is missing, install the runtime from [Microsoft](https://developer.microsoft.com/microsoft-edge/webview2/).
- A folder you can access as your normal Windows user.

NetTracker is Windows-specific. Go, Node.js and Wails are only required when building from source, not for the published portable executable.

## Install the portable release

1. Open [NetTracker Releases](https://github.com/ayushcmd/nettracker/releases/latest).
2. Download nettracker.exe from the release's assets. Confirm the repository owner and version.
3. Move the file into a stable user-writable folder, such as a NetTracker folder under your user profile.
4. Review any security warning. Verify the publisher/signature or checksum if provided. If you cannot establish trust, stop and build from the reviewed source or seek help. Do not override employer policies.
5. Double-click the executable. Look for the compact network bar on your desktop; the app is designed to stay above other windows and be hidden from the taskbar.
6. Drag the bar to a convenient location and open settings with the gear icon.

The published v1.1.0 asset is a portable EXE. No installer is required. An NSIS template in the source tree does not mean an installer is currently distributed.

## Start automatically with Windows

Open Settings → System → Start with Windows. This registers the executable for the current Windows user's sign-in, not as a system service. Windows Settings → Apps → Startup may independently disable it.

Keep the executable at its registered path. Disable startup before moving or renaming it, then launch the new copy and enable startup again. The development branch improves registration validation and reports failures; the v1.1.0 release has known startup issues.

## Update

Quit NetTracker using the power button in settings. Disable startup if the executable path will change. Download the next official release, replace the old executable, and launch it. Check settings and startup registration. Keep the previous known-good binary if rollback is needed; do not run both simultaneously.

## Remove

Disable startup inside NetTracker, quit, then delete the portable executable and its folder if it contains no other files. If startup registration remains after deletion, use Windows Startup Apps to disable the entry, or ask for support to remove only NetTracker's own registry value. WebView2 may retain per-app settings; deleting the EXE does not necessarily remove these. Do not delete shared WebView2 runtime files or unrelated registry entries.

See [privacy](PRIVACY.md) for local data and [troubleshooting](TROUBLESHOOTING.md) if the bar does not appear.
