import { useState, useEffect, useLayoutEffect, useRef } from "react";
import { GetNetStats, GetPing, GetConnections } from "../wailsjs/go/main/App";
import usePolling from "./usePolling";
import { WindowSetSize } from "../wailsjs/runtime/runtime";
import SettingsPanel from "./components/SettingsPanel";
import { themes } from "./themes";
import "./App.css";



const DEFAULT_SETTINGS = {
  theme: "glassmorphism",
  showDownload: true,
  showUpload: true,
  showPing: true,
  showConnections: false,
  showTotalRecv: false,
  showTotalSent: false,
  opacity: 90,
  refreshInterval: 1000,
};

function loadSettings() {
  try {
    const saved = JSON.parse(localStorage.getItem("nettracker_settings"));
    const result = { ...DEFAULT_SETTINGS };
    if (!saved || typeof saved !== "object") return result;
    for (const [key, value] of Object.entries(DEFAULT_SETTINGS)) {
      if (typeof value === "boolean" && typeof saved[key] === "boolean") result[key] = saved[key];
    }
    if (Object.hasOwn(themes, saved.theme)) result.theme = saved.theme;
    if (Number.isFinite(saved.opacity)) result.opacity = Math.max(30, Math.min(100, saved.opacity));
    if ([500, 1000, 2000].includes(saved.refreshInterval)) result.refreshInterval = saved.refreshInterval;
    return result;
  } catch { return { ...DEFAULT_SETTINGS }; }
}

export default function App() {
  const [settings, setSettings] = useState(loadSettings);
  const [showSettings, setShowSettings] = useState(false);
  const [barWidth, setBarWidth] = useState(300);
  const [storageError, setStorageError] = useState(false);
  const statsRow = useRef(null);
  const theme = themes[settings.theme];
  const stats = usePolling(GetNetStats, settings.refreshInterval);
  const ping = usePolling(GetPing, 2000, settings.showPing);
  const connections = usePolling(GetConnections, 5000, settings.showConnections);

  useEffect(() => {
    try {
      localStorage.setItem("nettracker_settings", JSON.stringify(settings));
      setStorageError(false);
    } catch { setStorageError(true); }
  }, [settings]);

  useLayoutEffect(() => {
    const element = statsRow.current;
    const measure = () => setBarWidth(Math.max(200, Math.ceil(element.scrollWidth + 54)));
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    WindowSetSize(showSettings ? Math.max(300, barWidth) : barWidth, showSettings ? 480 : 36);
  }, [barWidth, showSettings]);

  const toggleSettings = (e) => {
    e.stopPropagation();
    setShowSettings(value => !value);
  };

  return () => clearInterval(interval);
  }, [settings.refreshInterval]);

  const closeSettings = () => {
    setShowSettings(false);
    WindowSetSize(barWidth, 36);
  };

const toggleSettings = (e) => {
  e.stopPropagation();
  const next = !showSettings;
  setShowSettings(next);
  if (next) {
    OpenSettings();
  } else {
    CloseSettings(barWidth);
  }
};

  return (
    <div className="app-wrapper">
      <div className="bar" style={{
        background: theme.barBg,
        opacity: settings.opacity / 100,
        border: theme.barBorder,
        boxShadow: theme.barShadow,
        backdropFilter: theme.backdropFilter,
        fontFamily: theme.fontFamily,
        "--wails-draggable": "drag",
      }}>
        <div className="stats-row" ref={statsRow}>
          {settings.showDownload && (
            <StatChip label="DOWN" value={stats?.downloadSpeed ?? "—"} unit={stats?.downloadUnit ?? ""} color={theme.downColor} labelColor={theme.labelColor} />
          )}
          {settings.showUpload && (
            <StatChip label="UP" value={stats?.uploadSpeed ?? "—"} unit={stats?.uploadUnit ?? ""} color={theme.upColor} labelColor={theme.labelColor} />
          )}
          {settings.showPing && (
            <StatChip label="PING" value={ping ?? "—"} unit="" color={theme.pingColor} labelColor={theme.labelColor} />
          )}
          {settings.showConnections && (
            <StatChip label="CONN" value={connections ?? "—"} unit="" color={theme.connColor} labelColor={theme.labelColor} />
          )}
          {settings.showTotalRecv && (
            <StatChip label="TOTAL ↓" value={stats?.totalRecv ?? "—"} unit="" color={theme.downColor} labelColor={theme.labelColor} />
          )}
          {settings.showTotalSent && (
            <StatChip label="TOTAL ↑" value={stats?.totalSent ?? "—"} unit="" color={theme.upColor} labelColor={theme.labelColor} />
          )}
        </div>

        <button
          className="settings-btn"
          style={{ color: theme.labelColor, "--wails-draggable": "no-drag" }}
          onClick={toggleSettings}
          title="Settings" aria-label="Settings" aria-expanded={showSettings}
        >⚙</button>
      </div>

      {showSettings && (
        <SettingsPanel
          settings={settings}
          setSettings={setSettings}
          theme={theme}
          onClose={() => setShowSettings(false)}
          storageError={storageError}
        />
      )}
    </div>
  );
}

function StatChip({ label, value, unit, color, labelColor }) {
  return (
    <div className="stat-chip">
      <div className="stat-value" style={{ color }}>{value}<span className="stat-unit">{unit}</span></div>
      <div className="stat-label" style={{ color: labelColor }}>{label}</div>
    </div>
  );
}