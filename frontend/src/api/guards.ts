/**
 * Narrowing helpers for response bodies. Response bodies are untrusted JSON, so every
 * decoder starts from `unknown` and only accepts the exact shapes it knows.
 */

export function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

export function isString(value: unknown): value is string {
  return typeof value === 'string';
}

export function isBoolean(value: unknown): value is boolean {
  return typeof value === 'boolean';
}

/** A database id as sent in JSON: a positive integer that survives the round trip. */
export function isUserId(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value) && value > 0;
}

/** A non-empty string that Date.parse accepts (RFC 3339 timestamps from the API). */
export function isTimestamp(value: unknown): value is string {
  return isString(value) && value.length > 0 && !Number.isNaN(Date.parse(value));
}
