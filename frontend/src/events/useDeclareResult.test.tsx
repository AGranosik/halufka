import { QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter } from 'react-router';
import { describe, expect, it } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, heldReply, stubApi } from '../test/api';
import { failureOf } from './failures';
import { useEvent, useEventsList, usePoints } from './queries';
import {
  ANNA_CREATOR,
  BEN,
  EMPTY_LIST_BODY,
  EVENTS_URL,
  EVENT_URL,
  PAST,
  POINTS_URL,
  RESULT_URL,
  drawOf,
  eventPage,
  footballMatch,
  pointsRow,
  reply,
  resultOf,
  teamMember,
} from './testFixtures';
import { useDeclareResult } from './useDeclareResult';

const DRAW = drawOf([teamMember(ANNA_CREATOR)], [teamMember(BEN)]);
const RESULT_A = resultOf('A');

/** The finished football match of the creator, Anna, with a draw and no result. */
const MATCH = eventPage({
  isCreator: true,
  isParticipant: true,
  participants: [ANNA_CREATOR, BEN],
  kind: footballMatch(2),
  startsAt: PAST,
  latestDraw: DRAW,
});
const DECIDED = { ...MATCH, result: RESULT_A };

const POINTS_BEFORE = { points: [pointsRow(ANNA_CREATOR, 0), pointsRow(BEN, 0)] };
const POINTS_AFTER = { points: [pointsRow(ANNA_CREATOR, 1), pointsRow(BEN, 0)] };

function makeWrapper(entry: string) {
  const client = createQueryClient();
  return function Wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={[entry]}>{children}</MemoryRouter>
      </QueryClientProvider>
    );
  };
}

/**
 * The hook next to the event page, the room's event list and the room's points, each read once
 * before the request, so every read that follows the answer can be counted.
 */
async function renderDeclare(routes: Parameters<typeof stubApi>[0]) {
  const api = stubApi({
    [EVENT_URL]: [reply(200, MATCH), reply(200, DECIDED)],
    [EVENTS_URL]: reply(200, EMPTY_LIST_BODY),
    [POINTS_URL]: [reply(200, POINTS_BEFORE), reply(200, POINTS_AFTER)],
    ...routes,
  });
  const hook = renderHook(
    () => ({ declare: useDeclareResult(3, 21), event: useEvent(3, 21), list: useEventsList(3), points: usePoints(3) }),
    { wrapper: makeWrapper('/rooms/3/events/21') },
  );
  await waitFor(() => expect(hook.result.current.event.isSuccess).toBe(true));
  await waitFor(() => expect(hook.result.current.list.isSuccess).toBe(true));
  await waitFor(() => expect(hook.result.current.points.isSuccess).toBe(true));
  return { api, result: hook.result };
}

describe('useDeclareResult (EV10)', () => {
  it('sends the draw and the team, returns the result, and reads the event page and the points again first', async () => {
    const { api, result } = await renderDeclare({ [RESULT_URL]: reply(200, { result: RESULT_A }) });

    act(() => {
      result.current.declare.mutate({ drawId: DRAW.id, winningTeam: 'A' });
    });

    await waitFor(() => expect(result.current.declare.isSuccess).toBe(true));
    expect(result.current.declare.data).toEqual(RESULT_A);
    expect(api.bodies(RESULT_URL)).toEqual([{ drawId: DRAW.id, winningTeam: 'A' }]);
    // The success is reported only after the reads: the page already has the badge and the points the new total.
    expect(api.count(EVENT_URL)).toBe(2);
    expect(result.current.event.data?.result).toEqual(RESULT_A);
    expect(api.count(POINTS_URL)).toBe(2);
    expect(result.current.points.data).toEqual(POINTS_AFTER.points);
    // The room's event list shows no result (REQ-M065): it is not read again.
    expect(api.count(EVENTS_URL)).toBe(1);
  });

  it('sends winningTeam null to clear the result, returns null, and reads the event page again', async () => {
    const { api, result } = await renderDeclare({
      [EVENT_URL]: [reply(200, DECIDED), reply(200, MATCH)],
      [RESULT_URL]: reply(200, { result: null }),
    });

    act(() => {
      result.current.declare.mutate({ drawId: DRAW.id, winningTeam: null });
    });

    await waitFor(() => expect(result.current.declare.isSuccess).toBe(true));
    expect(result.current.declare.data).toBeNull();
    expect(api.bodies(RESULT_URL)).toEqual([{ drawId: DRAW.id, winningTeam: null }]);
    expect(api.count(EVENT_URL)).toBe(2);
    expect(result.current.event.data?.result).toBeNull();
    expect(api.count(POINTS_URL)).toBe(2);
  });

  it('is pending until the answer arrives, so the dialog can keep Save result disabled (REQ-M061)', async () => {
    const held = heldReply(reply(200, { result: RESULT_A }));
    const { api, result } = await renderDeclare({ [RESULT_URL]: held.handler });

    act(() => {
      result.current.declare.mutate({ drawId: DRAW.id, winningTeam: 'A' });
    });
    await waitFor(() => expect(result.current.declare.isPending).toBe(true));

    act(() => {
      held.release();
    });
    await waitFor(() => expect(result.current.declare.isSuccess).toBe(true));
    expect(api.count(RESULT_URL)).toBe(1);
  });

  it.each([
    ['event_not_finished', 'the start time the server has (section 5, clock skew)', { ...MATCH, startsAt: '2026-12-03T10:30:00Z' }],
    ['no_draw', 'whether there is a draw', { ...MATCH, latestDraw: null }],
    ['draw_not_latest', 'the latest draw (section 5)', { ...MATCH, latestDraw: drawOf([teamMember(BEN)], [teamMember(ANNA_CREATOR)], 13) }],
  ])('reads the event page again after 409 %s, before it reports the refusal, so the page has %s', async (code, _what, reread) => {
    const { api, result } = await renderDeclare({
      [EVENT_URL]: [reply(200, MATCH), reply(200, reread)],
      [RESULT_URL]: errorReply(409, code),
    });

    act(() => {
      result.current.declare.mutate({ drawId: DRAW.id, winningTeam: 'A' });
    });

    await waitFor(() => expect(result.current.declare.isError).toBe(true));
    expect(failureOf(result.current.declare.error)).toBe(code);
    expect(api.count(EVENT_URL)).toBe(2);
    expect(result.current.event.data).toEqual(reread);
    expect(api.count(EVENTS_URL)).toBe(1);
    expect(api.count(POINTS_URL)).toBe(1);
  });

  it('reads the event page and the room list again after a 404 (the event or the membership is gone)', async () => {
    const { api, result } = await renderDeclare({ [RESULT_URL]: errorReply(404, 'not_found') });

    act(() => {
      result.current.declare.mutate({ drawId: DRAW.id, winningTeam: 'A' });
    });

    await waitFor(() => expect(result.current.declare.isError).toBe(true));
    expect(failureOf(result.current.declare.error)).toBe('not_found');
    expect(api.count(EVENT_URL)).toBe(2);
    expect(api.count(EVENTS_URL)).toBe(2);
    expect(api.count(POINTS_URL)).toBe(1);
  });

  it.each([
    [403, 'not_creator', 'not_creator'],
    [409, 'not_football_match', 'not_football_match'],
    [400, 'validation_failed', 'validation'],
    [403, 'origin_forbidden', 'origin'],
    [500, 'internal', 'server'],
  ])('reads nothing again after HTTP %i %s', async (status, code, failure) => {
    const { api, result } = await renderDeclare({ [RESULT_URL]: errorReply(status, code) });

    act(() => {
      result.current.declare.mutate({ drawId: DRAW.id, winningTeam: 'A' });
    });

    await waitFor(() => expect(result.current.declare.isError).toBe(true));
    expect(failureOf(result.current.declare.error)).toBe(failure);
    expect(api.count(EVENT_URL)).toBe(1);
    expect(api.count(EVENTS_URL)).toBe(1);
    expect(api.count(POINTS_URL)).toBe(1);
  });
});
