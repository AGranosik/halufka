import { act } from '@testing-library/react';

/**
 * What the browser reports when the person comes back to the window and when the network
 * returns. TanStack Query listens to exactly these events.
 */
export async function returnToWindow(): Promise<void> {
  await act(async () => {
    window.dispatchEvent(new Event('visibilitychange'));
    window.dispatchEvent(new Event('offline'));
    window.dispatchEvent(new Event('online'));
    await settle();
  });
}

/** Lets stubbed requests and their handlers finish. */
export function settle(): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, 20));
}
