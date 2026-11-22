import { vi } from 'vitest';

export type FetchImpl = (input: string, init?: RequestInit) => Promise<Response>;

export function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
}

export function textResponse(status: number, text: string): Response {
  return new Response(text, { status, headers: { 'Content-Type': 'text/html' } });
}

export const okResponse = (): Response => jsonResponse(200, { status: 'ok', db: 'ok' });

export type Pending = { signal: AbortSignal | undefined; resolve: (response: Response) => void };

/**
 * A fetch that never settles by itself. Like the real fetch it rejects with
 * `init.signal.reason` when the signal aborts. Every call is recorded in `calls`.
 */
export function pendingFetch(calls: Pending[]): FetchImpl {
  return (_input, init) =>
    new Promise<Response>((resolve, reject) => {
      const signal = init?.signal ?? undefined;
      calls.push({ signal, resolve });
      if (!signal) return;
      // Mirrors real fetch, which rejects with the signal's reason verbatim (a DOMException),
      // also when the signal is already aborted.
      const rejectWithReason = (): void => {
        // eslint-disable-next-line @typescript-eslint/prefer-promise-reject-errors
        reject(signal.reason);
      };
      if (signal.aborted) rejectWithReason();
      else signal.addEventListener('abort', rejectWithReason);
    });
}

/** A 200 response whose body never ends; the body stream errors with the signal's reason on abort. */
export function hangingBodyFetch(): FetchImpl {
  return (_input, init) => {
    const signal = init?.signal;
    const body = new ReadableStream<Uint8Array>({
      start(controller) {
        signal?.addEventListener('abort', () => {
          controller.error(signal.reason);
        });
      },
    });
    return Promise.resolve(new Response(body, { status: 200 }));
  };
}

export function stubFetch(impl: FetchImpl) {
  const fn = vi.fn(impl);
  vi.stubGlobal('fetch', fn);
  return fn;
}
