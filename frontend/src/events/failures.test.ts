import { describe, expect, it } from 'vitest';
import { ApiRequestError, type ApiError } from '../api/client';
import { failureOf } from './failures';

const refusal = (code: string): ApiError => ({ kind: 'api', status: 409, code, message: 'Refused.', requestId: 'r1' });

describe('failureOf (events)', () => {
  it.each([
    ['unauthenticated', 'session'],
    ['validation_failed', 'validation'],
    ['not_found', 'not_found'],
    ['not_creator', 'not_creator'],
    ['creator_cannot_leave', 'creator_cannot_leave'],
    ['cannot_remove_creator', 'cannot_remove_creator'],
    ['event_full', 'event_full'],
    ['event_passed', 'event_passed'],
    ['max_below_participants', 'max_below_participants'],
    ['origin_forbidden', 'origin'],
    ['not_football_match', 'not_football_match'],
    ['selected_not_participant', 'selected_not_participant'],
    ['event_not_finished', 'event_not_finished'],
    ['no_draw', 'no_draw'],
    ['draw_not_latest', 'draw_not_latest'],
    ['result_declared', 'result_declared'],
  ])('maps the code %s to %s', (code, failure) => {
    expect(failureOf(new ApiRequestError(refusal(code)))).toBe(failure);
  });

  it('maps a rooms-only code to server, because events have their own codes', () => {
    expect(failureOf(new ApiRequestError(refusal('room_full')))).toBe('server');
  });

  it.each(['constructor', 'toString', 'no_such_code'])('maps the unknown code %s to server', (code) => {
    expect(failureOf(new ApiRequestError(refusal(code)))).toBe('server');
  });

  it('maps a network failure to network', () => {
    expect(failureOf(new ApiRequestError({ kind: 'network' }))).toBe('network');
  });

  it.each<ApiError>([
    { kind: 'invalid_response', status: 200 },
    { kind: 'unexpected', status: 502 },
    { kind: 'rate_limited', status: 429, retryAfterSeconds: null, requestId: null },
  ])('maps the answer %o to server, because events have no rate limit', (apiError) => {
    expect(failureOf(new ApiRequestError(apiError))).toBe('server');
  });

  it('maps an error that is not an API request error to server', () => {
    expect(failureOf(new Error('boom'))).toBe('server');
    expect(failureOf(undefined)).toBe('server');
  });
});
