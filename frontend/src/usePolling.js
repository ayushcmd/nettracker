import { useEffect, useRef, useState } from "react";

// Only one request per metric can be in flight, including across effect
// restarts. Results from cancelled effects never overwrite current readings.
export default function usePolling(read, interval, enabled = true) {
  const [value, setValue] = useState(null);
  const inFlight = useRef(false);

  useEffect(() => {
    let active = true;
    let timer;
    if (!enabled) {
      setValue(null);
      return;
    }

    async function poll() {
      if (!active) return;
      if (inFlight.current) {
        timer = setTimeout(poll, 50);
        return;
      }
      inFlight.current = true;
      const start = performance.now();
      try {
        const next = await read();
        if (active) setValue(next);
      } catch (error) {
        if (active) setValue(null);
        console.error(error);
      } finally {
        inFlight.current = false;
        if (active) timer = setTimeout(poll, Math.max(0, interval - (performance.now() - start)));
      }
    }
    poll();
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [read, interval, enabled]);

  return enabled ? value : null;
}
