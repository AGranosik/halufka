import { act, screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { unwrap } from '../api/client';
import { ME, USER, noSession, stubApi, userReply } from '../test/api';
import { renderApp } from '../test/renderApp';
import { SESSION_QUERY_KEY } from '../session/session';
import { listRooms } from './api';

/** The room routes need a session (REQ-R001, REQ-R002); a session that ends leads to the login screen (REQ-R033; auth REQ-072). */

const ENDED = 'Your session has ended. Log in again.';
const ROOMS = 'GET /api/v1/rooms';
const ROOM_PATHS = ['/rooms', '/rooms/new', '/rooms/7'];

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });

/** The session check is over: no busy skeleton is left on screen. */
const checkSettled = () => waitFor(() => expect(document.querySelector('[aria-busy="true"]')).toBeNull());

describe('room routes for a visitor', () => {
  it.each(ROOM_PATHS)('sends a visitor who opens %s to the login page, with no session notice', async (path) => {
    stubApi({ [ME]: noSession });
    renderApp(path);
    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.queryByText(ENDED)).not.toBeInTheDocument();
  });
});

describe('room routes for a signed-in user', () => {
  it.each(ROOM_PATHS)('shows %s without a login screen, after one session check', async (path) => {
    const api = stubApi({ [ME]: userReply(USER) });
    renderApp(path);
    await checkSettled();
    expect(api.count(ME)).toBe(1);
    expect(screen.queryByRole('heading', { name: 'Log in' })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Page not found' })).not.toBeInTheDocument();
    expect(screen.getByRole('main')).toBeInTheDocument();
  });
});

describe('a session that ends on a room route', () => {
  it.each(ROOM_PATHS)('leads %s to the login page with the notice', async (path) => {
    stubApi({ [ME]: [userReply(USER), noSession] });
    const { client } = renderApp(path);
    await checkSettled();

    await act(() => client.invalidateQueries({ queryKey: SESSION_QUERY_KEY }));

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
  });

  it('is noticed when a room request answers 401, and no room data is kept', async () => {
    stubApi({ [ME]: userReply(USER), [ROOMS]: noSession });
    const { client } = renderApp('/rooms');
    await checkSettled();

    await act(() =>
      client.prefetchQuery({ queryKey: ['rooms', 'list'], queryFn: async () => unwrap(await listRooms()) }),
    );

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
    await waitFor(() => expect(client.getQueryData(['rooms', 'list'])).toBeUndefined());
  });
});
