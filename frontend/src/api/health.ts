export const HEALTH_TIMEOUT_MS = 30_000;

export const ERROR_CODES = {
  network: 'network',
  timeout: 'timeout',
  badResponse: 'bad_response',
} as const;

export type HealthData = { status: 'ok'; db: 'ok' };
export type HealthError = {
  kind: 'error';
  /** Envelope code from the server, or one of ERROR_CODES. Unknown codes pass through. */
  code: string;
  message: string;
  status?: number;
  requestId?: string;
};
export type HealthResult = { kind: 'ok'; data: HealthData } | HealthError;

function baseUrl(): string {
  return (import.meta.env.VITE_API_BASE_URL ?? '').replace(/\/+$/, '');
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function parseEnvelope(body: unknown): { code: string; message: string; requestId?: string } | null {
  if (!isRecord(body) || !isRecord(body.error)) return null;
  const { code, message, requestId } = body.error;
  if (typeof code !== 'string' || typeof message !== 'string') return null;
  return typeof requestId === 'string' ? { code, message, requestId } : { code, message };
}

function isHealthy(status: number, body: unknown): boolean {
  return status === 200 && isRecord(body) && body.status === 'ok' && body.db === 'ok';
}

/**
 * Calls GET /api/v1/health. Resolves with a result for every server, network and
 * timeout outcome. Rejects (with fetch's own abort error) only when the CALLER aborts
 * `opts.signal`: that is not an outcome of the call, so the caller discards it.
 */
export async function checkHealth(opts: { signal?: AbortSignal } = {}): Promise<HealthResult> {
  const { signal } = opts;
  const controller = new AbortController();
  let timedOut = false;
  const timer = setTimeout(() => {
    timedOut = true;
    controller.abort();
  }, HEALTH_TIMEOUT_MS);
  const onAbort = (): void => {
    controller.abort();
  };
  signal?.addEventListener('abort', onAbort);
  if (signal?.aborted) controller.abort();

  const timeoutResult: HealthError = {
    kind: 'error',
    code: ERROR_CODES.timeout,
    message: 'The server did not answer in time.',
  };

  try {
    let res: Response;
    try {
      res = await fetch(`${baseUrl()}/api/v1/health`, { method: 'GET', signal: controller.signal });
    } catch (err) {
      if (timedOut) return timeoutResult;
      if (controller.signal.aborted) throw err;
      return { kind: 'error', code: ERROR_CODES.network, message: 'Could not reach the server.' };
    }

    let body: unknown;
    try {
      body = await res.json();
    } catch (err) {
      if (timedOut) return timeoutResult;
      if (controller.signal.aborted) throw err;
      // Unparsable body: falls through to bad_response below.
    }

    if (isHealthy(res.status, body)) return { kind: 'ok', data: { status: 'ok', db: 'ok' } };
    const envelope = res.status === 200 ? null : parseEnvelope(body);
    if (envelope) return { kind: 'error', status: res.status, ...envelope };
    return {
      kind: 'error',
      code: ERROR_CODES.badResponse,
      message: 'The server sent an unexpected response.',
      status: res.status,
    };
  } finally {
    clearTimeout(timer);
    signal?.removeEventListener('abort', onAbort);
  }
}
