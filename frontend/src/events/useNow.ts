import { useEffect, useState } from 'react';

/** How often the screen looks at the clock again, so a time that passes while it is open is shown as past. */
const TICK_MS = 30_000;

/** The current time, kept up to date while the screen is open (for the past and full rules). */
export function useNow(): Date {
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const timer = setInterval(() => setNow(new Date()), TICK_MS);
    return () => clearInterval(timer);
  }, []);
  return now;
}
