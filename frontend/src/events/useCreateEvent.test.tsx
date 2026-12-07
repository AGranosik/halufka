import { QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { MemoryRouter, useLocation } from 'react-router';
import { describe, expect, it } from 'vitest';
import { createQueryClient } from '../app/queryClient';
import { errorReply, heldReply, stubApi } from '../test/api';
import { jsonResponse } from '../test/fetch';
import type { EventDraft } from './api';
import { useCreateEvent } from './useCreateEvent';
import { useEventsList } from './queries';

const RECORD = {
  id: 21,
  roomId: 3,
  name: 'Padel',
  startsAt: '2026-12-07T14:30:00Z',
  maximumUsers: 4,
  participantCount: 1,
  type: null,
  teamSize: null,
};
/** The body of an event with no type: today's three fields only. */
const BODY = { name: 'Padel', startsAt: '2026-12-07T14:30:00Z', maximumUsers: 4 };
const DRAFT: EventDraft = { ...BODY, type: null };
const CREATE_URL = 'POST /api/v1/rooms/3/events';
const LIST_URL = 'GET /api/v1/rooms/3/events';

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

describe('useCreateEvent (EV1)', () => {
  it('creates the event and opens its page, with the state that says it was created', async () => {
    const api = stubApi({ [CREATE_URL]: () => jsonResponse(201, RECORD) });
    const { result } = renderHook(() => ({ create: useCreateEvent(3), location: useLocation() }), {
      wrapper: makeWrapper('/rooms/3/events/new'),
    });

    act(() => {
      result.current.create.create(DRAFT);
    });

    await waitFor(() => expect(result.current.location.pathname).toBe('/rooms/3/events/21'));
    expect(result.current.location.state).toEqual({ createdEvent: true });
    expect(api.bodies(CREATE_URL)).toEqual([BODY]);
  });

  it('creates a football match with its type and team size (REQ-T015)', async () => {
    const match = { ...RECORD, maximumUsers: 12, type: 'football_match', teamSize: 10 };
    const api = stubApi({ [CREATE_URL]: () => jsonResponse(201, match) });
    const { result } = renderHook(() => ({ create: useCreateEvent(3), location: useLocation() }), {
      wrapper: makeWrapper('/rooms/3/events/new'),
    });

    act(() => {
      result.current.create.create({ ...BODY, maximumUsers: 12, type: 'football_match', teamSize: 10 });
    });

    await waitFor(() => expect(result.current.location.pathname).toBe('/rooms/3/events/21'));
    expect(api.bodies(CREATE_URL)).toEqual([{ ...BODY, maximumUsers: 12, type: 'football_match', teamSize: 10 }]);
  });

  it('stays busy while the request is pending, so a second press cannot create a second event', async () => {
    const held = heldReply(() => jsonResponse(201, RECORD));
    const api = stubApi({ [CREATE_URL]: held.handler });
    const { result } = renderHook(() => ({ create: useCreateEvent(3), location: useLocation() }), {
      wrapper: makeWrapper('/rooms/3/events/new'),
    });

    act(() => {
      result.current.create.create(DRAFT);
    });
    await waitFor(() => expect(result.current.create.busy).toBe(true));

    act(() => {
      held.release();
    });
    await waitFor(() => expect(result.current.location.pathname).toBe('/rooms/3/events/21'));
    expect(api.count(CREATE_URL)).toBe(1);
  });

  it('shows the refusal and stays on the form', async () => {
    stubApi({ [CREATE_URL]: errorReply(400, 'validation_failed') });
    const { result } = renderHook(() => ({ create: useCreateEvent(3), location: useLocation() }), {
      wrapper: makeWrapper('/rooms/3/events/new'),
    });

    act(() => {
      result.current.create.create(DRAFT);
    });

    await waitFor(() => expect(result.current.create.failure).toBe('validation'));
    expect(result.current.location.pathname).toBe('/rooms/3/events/new');
    expect(result.current.create.busy).toBe(false);
  });

  it('reads the event list of the room again after the event is created', async () => {
    const api = stubApi({
      [CREATE_URL]: () => jsonResponse(201, RECORD),
      [LIST_URL]: [() => jsonResponse(200, { events: [] }), () => jsonResponse(200, { events: [RECORD] })],
    });
    const { result } = renderHook(() => ({ create: useCreateEvent(3), list: useEventsList(3) }), {
      wrapper: makeWrapper('/rooms/3/events/new'),
    });
    await waitFor(() => expect(result.current.list.isSuccess).toBe(true));

    act(() => {
      result.current.create.create(DRAFT);
    });

    await waitFor(() => expect(api.count(LIST_URL)).toBe(2));
  });
});
