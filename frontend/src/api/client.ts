import { isRecord } from './guards';

/**
 * The one fetch wrapper for the API. Every call sends credentials, no custom headers, and
 * resolves to a result. A rejected fetch becomes a `network` error; nothing here throws.
 */

export type ApiError =
  /** The request never got an answer (offline, DNS, connection reset, body cut off). */
  | { kind: 'network' }
  /** A 2xx answer whose body is not the JSON the caller expects. */
  | { kind: 'invalid_response'; status: number }
  /** A non-2xx answer whose body is not the error envelope (for example an HTML 502). */
  | { kind: 'unexpected'; status: number }
  /** 429 from the rate limit. `retryAfterSeconds` is null when the header is missing or unreadable. */
  | { kind: 'rate_limited'; status: 429; retryAfterSeconds: number | null; requestId: string | null }
  /** Any other non-2xx answer with the error envelope `{ error: { code, message, requestId } }`. */
  | { kind: 'api'; status: number; code: string; message: string; requestId: string };

export type ApiResult<T> = { ok: true; data: T } | { ok: false; error: ApiError };

/** Returns the typed value, or undefined when the JSON does not match. */
export type Decoder<T> = (value: unknown) => T | undefined;

export type HttpMethod = 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';

/** Thrown only by `unwrap`, for callers that want an exception (for example TanStack Query). */
export class ApiRequestError extends Error {
  readonly apiError: ApiError;

  constructor(apiError: ApiError) {
    super(`API request failed: ${apiError.kind}`);
    this.name = 'ApiRequestError';
    this.apiError = apiError;
  }
}

export function unwrap<T>(result: ApiResult<T>): T {
  if (result.ok) return result.data;
  throw new ApiRequestError(result.error);
}

function baseUrl(): string {
  return (import.meta.env.VITE_API_BASE_URL ?? '').replace(/\/+$/, '');
}

type RawResponse = { status: number; headers: Headers; text: string };
type Sent = { ok: true; raw: RawResponse } | { ok: false; error: ApiError };

async function send(method: HttpMethod, path: string, body: unknown): Promise<Sent> {
  const init: RequestInit = {
    method,
    credentials: 'include',
    ...(body === undefined ? {} : { body: JSON.stringify(body) }),
  };
  try {
    const response = await fetch(`${baseUrl()}${path}`, init);
    const text = await response.text();
    return { ok: true, raw: { status: response.status, headers: response.headers, text } };
  } catch {
    return { ok: false, error: { kind: 'network' } };
  }
}

function isSuccess(status: number): boolean {
  return status >= 200 && status < 300;
}

function parseJson(text: string): { ok: true; value: unknown } | { ok: false } {
  try {
    const value: unknown = JSON.parse(text);
    return { ok: true, value };
  } catch {
    return { ok: false };
  }
}

type Envelope = { code: string; message: string; requestId: string };

function parseEnvelope(text: string): Envelope | null {
  const parsed = parseJson(text);
  const body = parsed.ok ? parsed.value : undefined;
  if (!isRecord(body) || !isRecord(body.error)) return null;
  const { code, message, requestId } = body.error;
  if (typeof code !== 'string' || typeof message !== 'string' || typeof requestId !== 'string') return null;
  return { code, message, requestId };
}

/**
 * Retry-After is either delta-seconds or an HTTP date (RFC 9110). Returns null when neither parses.
 */
export function parseRetryAfter(header: string | null, now: number): number | null {
  if (header === null) return null;
  const value = header.trim();
  if (/^\d+$/.test(value)) return Number(value);
  const at = Date.parse(value);
  if (Number.isNaN(at)) return null;
  return Math.max(0, Math.ceil((at - now) / 1000));
}

function toApiError(raw: RawResponse): ApiError {
  const envelope = parseEnvelope(raw.text);
  if (raw.status === 429) {
    return {
      kind: 'rate_limited',
      status: 429,
      retryAfterSeconds: parseRetryAfter(raw.headers.get('Retry-After'), Date.now()),
      requestId: envelope?.requestId ?? null,
    };
  }
  if (envelope) return { kind: 'api', status: raw.status, ...envelope };
  return { kind: 'unexpected', status: raw.status };
}

/** For endpoints that answer with a JSON body. A 2xx body must pass `decode`. */
export async function requestJson<T>(
  method: HttpMethod,
  path: string,
  decode: Decoder<T>,
  body?: unknown,
): Promise<ApiResult<T>> {
  const sent = await send(method, path, body);
  if (!sent.ok) return { ok: false, error: sent.error };
  const { status, text } = sent.raw;
  if (!isSuccess(status)) return { ok: false, error: toApiError(sent.raw) };
  const parsed = parseJson(text);
  const data = parsed.ok ? decode(parsed.value) : undefined;
  if (data === undefined) return { ok: false, error: { kind: 'invalid_response', status } };
  return { ok: true, data };
}

/** For endpoints that answer 204 (or any 2xx) and carry nothing the UI needs. */
export async function requestNoContent(method: HttpMethod, path: string, body?: unknown): Promise<ApiResult<void>> {
  const sent = await send(method, path, body);
  if (!sent.ok) return { ok: false, error: sent.error };
  if (!isSuccess(sent.raw.status)) return { ok: false, error: toApiError(sent.raw) };
  return { ok: true, data: undefined };
}
