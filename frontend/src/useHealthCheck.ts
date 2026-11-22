import { useCallback, useEffect, useRef, useState } from 'react';
import { checkHealth, type HealthError } from './api/health';

/** The "waking the server up" message appears once a check has been running this long. */
export const SLOW_AFTER_MS = 3000;

export type View = { phase: 'loading' | 'slow' | 'ok' } | { phase: 'error'; error: HealthError };

/**
 * Runs the health check on mount and on `recheck`. At most one run is in flight; a run
 * that is superseded or unmounted is aborted and its outcome is discarded.
 *
 * The run is written with promise callbacks (not async/await) so that state is only set
 * from callbacks, never synchronously in the effect body.
 */
export function useHealthCheck(): { view: View; recheck: () => void } {
  const [view, setView] = useState<View>({ phase: 'loading' });
  const inFlightRef = useRef(false);
  const controllerRef = useRef<AbortController | null>(null);
  const slowTimerRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

  const start = useCallback(() => {
    if (inFlightRef.current) return;
    inFlightRef.current = true;
    const controller = new AbortController();
    controllerRef.current = controller;
    // Each run owns its slow timer id, so a late `finally` of an older run never clears a newer one.
    const slowTimer = setTimeout(() => {
      setView({ phase: 'slow' });
    }, SLOW_AFTER_MS);
    slowTimerRef.current = slowTimer;

    checkHealth({ signal: controller.signal })
      .then(
        (result) => {
          if (controllerRef.current !== controller) return;
          setView(result.kind === 'ok' ? { phase: 'ok' } : { phase: 'error', error: result });
        },
        (err: unknown) => {
          // Only this run's own abort (unmount, StrictMode re-mount) is expected and swallowed.
          if (!controller.signal.aborted) throw err;
        },
      )
      .finally(() => {
        clearTimeout(slowTimer);
        if (controllerRef.current === controller) {
          controllerRef.current = null;
          inFlightRef.current = false;
        }
      })
      .catch((err: unknown) => {
        console.error(err);
      });
  }, []);

  useEffect(() => {
    start();
    return () => {
      controllerRef.current?.abort();
      clearTimeout(slowTimerRef.current);
      controllerRef.current = null;
      inFlightRef.current = false;
    };
  }, [start]);

  const recheck = useCallback(() => {
    if (inFlightRef.current) return;
    setView({ phase: 'loading' });
    start();
  }, [start]);

  return { view, recheck };
}
