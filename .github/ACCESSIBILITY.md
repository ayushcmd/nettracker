# Accessibility

NetTracker aims to provide a compact, readable network monitor that people can operate without relying only on a mouse, color or vision. This is an accessibility goal, not a declaration of WCAG conformance or completed assistive-technology certification.

## Current implementation and limitations

The current development branch includes semantic switch buttons with accessible names and states, a named settings button, visible keyboard focus styling and a separate opacity setting for the bar. The settings body can scroll. These changes require verification in the Windows desktop application. Older release binaries may behave differently.

Known areas to evaluate include dragging and recovering the frameless window without a mouse, screen reader announcements for changing metrics, theme contrast, high-contrast mode, scaling, and multi-monitor behavior. Do not rely on color alone when designing new indicators.

## Report an accessibility barrier

Open a [bug report](https://github.com/ayushcmd/nettracker/issues/new/choose) and identify the accessibility impact. Include the version, Windows build, display scaling, input method or assistive technology (if comfortable), the steps that cause the barrier, and what would make the action usable. You do not need to disclose a disability or medical information.

Contributors should check keyboard focus order, accessible names and states, contrast, zoom/scaling, and equivalent ways to perform actions. See [testing](../docs/TESTING.md) and the [Code of Conduct](CODE_OF_CONDUCT.md).
