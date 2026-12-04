import { useState, useEffect } from "react";
import { Quit } from "../../wailsjs/runtime/runtime";
import { GetStartup, SetStartup } from "../../wailsjs/go/main/App";

export default function SettingsPanel({ settings, setSettings, theme, onClose, storageError }) {
  const update = (key, value) => setSettings(prev => ({ ...prev, [key]: value }));
  const [startupEnabled, setStartupEnabled] = useState(false);
  const [startupBusy, setStartupBusy] = useState(true);
  const [startupError, setStartupError] = useState("");

  useEffect(() => {
    let active = true;
    GetStartup().then(value => {
      if (active) setStartupEnabled(value);
    }).catch(() => {
      if (active) setStartupError("Could not read startup registration.");
    }).finally(() => {
      if (active) setStartupBusy(false);
    });
    return () => { active = false; };
  }, []);

  const toggleStartup = async (val) => {
    if (startupBusy) return;
    setStartupBusy(true);
    setStartupError("");
    try {
      if (!await SetStartup(val)) throw new Error("Registry update failed");
      const actual = await GetStartup();
      setStartupEnabled(actual);
      if (actual !== val) setStartupError("Startup registration did not change.");
    } catch {
      setStartupError("Could not update startup registration. Try again.");
      try { setStartupEnabled(await GetStartup()); } catch { /* Keep previous state. */ }
    } finally { setStartupBusy(false); }
  };

  return (
    <div className="settings-panel" style={{
      background: theme.panelBg,
      border: theme.barBorder,
      boxShadow: theme.barShadow,
      backdropFilter: theme.backdropFilter,
      fontFamily: theme.fontFamily,
      color: theme.labelColor,
    }}>
      <div className="settings-header">
        <span style={{ color: theme.brandColor, fontWeight: 700 }}>⚙ Settings</span>
        <div style={{ display: "flex", gap: 6 }}>
          <button className="close-btn" style={{ color: "#ef4444" }} onClick={Quit} title="Quit" aria-label="Quit NetTracker">⏻</button>
          <button className="close-btn" style={{ color: theme.labelColor }} onClick={onClose} title="Close settings" aria-label="Close settings">✕</button>
        </div>
      </div>

      <div className="settings-body">
      {storageError && <p role="alert" className="settings-error">Settings could not be saved.</p>}
      <Section label="Theme" color={theme.brandColor}>
        <div className="theme-grid">
          {["glassmorphism", "tokyonight", "ironman", "pacman"].map(t => (
            <button
              key={t}
              className={`theme-btn ${settings.theme === t ? "active" : ""}`}
              style={{
                borderColor: settings.theme === t ? theme.brandColor : theme.dividerColor,
                color: settings.theme === t ? theme.brandColor : theme.labelColor,
                background: settings.theme === t ? theme.brandColor + "22" : "transparent",
              }}
              onClick={() => update("theme", t)}
            >
              {t === "glassmorphism" && "🔮 Glass"}
              {t === "tokyonight" && "🌃 Tokyo"}
              {t === "ironman" && "🔴 Iron Man"}
              {t === "pacman" && "🟡 Pac-Man"}
            </button>
          ))}
        </div>
      </Section>

      <Section label="Display" color={theme.brandColor}>
        {[
          ["showDownload", "↓ Download Speed"],
          ["showUpload", "↑ Upload Speed"],
          ["showPing", "◉ Ping"],
          ["showConnections", "⇌ Connections"],
          ["showTotalRecv", "▼ Total Downloaded"],
          ["showTotalSent", "▲ Total Uploaded"],
        ].map(([key, label]) => (
          <ToggleRow key={key} label={label} value={settings[key]} onChange={v => update(key, v)} theme={theme} />
        ))}
      </Section>

      <Section label="Opacity" color={theme.brandColor}>
        <div className="slider-row">
          <input
            type="range" aria-label="Bar opacity" min="30" max="100" value={settings.opacity}
            onChange={e => update("opacity", Number(e.target.value))}
            style={{ accentColor: theme.brandColor }}
          />
          <span style={{ color: theme.brandColor, minWidth: 36 }}>{settings.opacity}%</span>
        </div>
      </Section>

      <Section label="Refresh Rate" color={theme.brandColor}>
        <div className="theme-grid">
          {[500, 1000, 2000].map(ms => (
            <button
              key={ms}
              className={`theme-btn ${settings.refreshInterval === ms ? "active" : ""}`}
              style={{
                borderColor: settings.refreshInterval === ms ? theme.brandColor : theme.dividerColor,
                color: settings.refreshInterval === ms ? theme.brandColor : theme.labelColor,
                background: settings.refreshInterval === ms ? theme.brandColor + "22" : "transparent",
              }}
              onClick={() => update("refreshInterval", ms)}
            >
              {ms === 500 ? "0.5s" : ms === 1000 ? "1s" : "2s"}
            </button>
          ))}
        </div>
      </Section>

      <Section label="System" color={theme.brandColor}>
        <ToggleRow
          label="Start with Windows (registered)"
          disabled={startupBusy}
          value={startupEnabled}
          onChange={toggleStartup}
          theme={theme}
        />
        {startupError && <p role="alert" className="settings-error">{startupError}</p>}
        <small>Keep the executable in the same location. Windows Startup Apps can disable it separately.</small>
      </Section>
      </div>
    </div>
  );
}

function Section({ label, color, children }) {
  return (
    <div className="settings-section">
      <div className="section-label" style={{ color }}>{label}</div>
      {children}
    </div>
  );
}

function ToggleRow({ label, value, onChange, theme, disabled = false }) {
  return (
    <div className="toggle-row">
      <span>{label}</span>
      <button type="button" role="switch" aria-label={label} aria-checked={value} disabled={disabled}
        className={`toggle ${value ? "on" : "off"}`}
        style={{ background: value ? theme.brandColor : theme.dividerColor }}
        onClick={() => onChange(!value)}
      >
        <span className="toggle-knob" />
      </button>
    </div>
  );
}