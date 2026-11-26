import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { listUsers } from '../api/admin';
import { unwrap } from '../api/client';
import {
  ADMIN,
  ADMIN_ROW,
  ANNA_DETAIL,
  ME,
  USER,
  USERS,
  detailReply,
  heldReply,
  noSession,
  serverError,
  stubApi,
  userReply,
  userRoute,
  usersReply,
} from '../test/api';
import { renderApp } from '../test/renderApp';
import { SESSION_QUERY_KEY } from './session';

const ENDED = 'Your session has ended. Log in again.';
const GENERIC = 'Something went wrong. Check your connection and try again.';

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });

describe('protected routes', () => {
  it.each(['/welcome', '/admin', '/admin/users/42'])(
    'sends a visitor who opens %s to the login page, with no session notice',
    async (path) => {
      stubApi({ [ME]: noSession });
      renderApp(path);
      expect(await heading('Log in')).toBeInTheDocument();
      expect(screen.queryByText(ENDED)).not.toBeInTheDocument();
    },
  );

  it.each([
    ['/admin', 'Users'],
    ['/admin/users/42', 'Anna Kovacs'],
  ])('opens %s for the admin', async (path, title) => {
    stubApi({ [ME]: userReply(ADMIN), [USERS]: usersReply(ADMIN_ROW), [userRoute(42)]: detailReply(ANNA_DETAIL) });
    renderApp(path);
    expect(await heading(title)).toBeInTheDocument();
  });

  it.each(['/admin', '/admin/users/42'])('sends a non-admin who opens %s to the login page', async (path) => {
    const api = stubApi({ [ME]: userReply(USER) });
    renderApp(path);
    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.queryByText(ENDED)).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: /^Users?$/ })).not.toBeInTheDocument();
    expect(api.count(USERS) + api.count(userRoute(42))).toBe(0);
  });

  it('shows a busy placeholder, and no page content, while the session is checked', async () => {
    const held = heldReply(userReply(USER));
    stubApi({ [ME]: held.handler });
    renderApp('/welcome');
    expect(screen.getByRole('main').querySelector('[aria-busy="true"]')).not.toBeNull();
    expect(screen.queryByRole('heading')).not.toBeInTheDocument();
    held.release();
    expect(await heading('Welcome, Anna Kovacs')).toBeInTheDocument();
  });

  it('shows the generic error with a retry when the session cannot be checked', async () => {
    stubApi({ [ME]: [serverError, userReply(USER)] });
    renderApp('/welcome');
    expect(await screen.findByRole('alert')).toHaveTextContent(GENERIC);
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await heading('Welcome, Anna Kovacs')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
});

describe('a session that ends', () => {
  it('leads to the login page with the notice, and leaves no old data on screen or in the cache', async () => {
    stubApi({ [ME]: [userReply(USER), noSession] });
    const { client } = renderApp('/welcome');
    await heading('Welcome, Anna Kovacs');
    client.setQueryData(['admin', 'users'], ['secret']);

    await act(() => client.invalidateQueries({ queryKey: SESSION_QUERY_KEY }));

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
    expect(screen.queryByText(/Anna|Kovacs/)).not.toBeInTheDocument();
    expect(client.getQueryData(['admin', 'users'])).toBeUndefined();
    const cached = client
      .getQueryCache()
      .getAll()
      .map((query): unknown => query.state.data);
    expect(JSON.stringify(cached)).not.toMatch(/Anna|secret/);
  });

  it('is also noticed when another request answers 401', async () => {
    stubApi({ [ME]: userReply(ADMIN), 'GET /api/v1/admin/users': [usersReply(ADMIN_ROW), noSession] });
    const { client } = renderApp('/admin');
    await heading('Users');
    await screen.findByRole('link', { name: 'peter.h' });

    await act(() =>
      client.prefetchQuery({ queryKey: ['admin', 'users'], queryFn: async () => unwrap(await listUsers()) }),
    );

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
  });

  it('is checked again when the user moves to a route with another guard', async () => {
    stubApi({ [ME]: [userReply(ADMIN), noSession] });
    renderApp('/welcome', ['/admin']);
    await heading('Welcome, Peter Hall');
    await userEvent.click(screen.getByRole('link', { name: 'go /admin' }));
    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
  });

  it('shows the notice once: a later visit without a session has none', async () => {
    stubApi({ [ME]: [userReply(USER), noSession] });
    const { client } = renderApp('/welcome', ['/welcome']);
    await heading('Welcome, Anna Kovacs');
    await act(() => client.invalidateQueries({ queryKey: SESSION_QUERY_KEY }));
    await screen.findByText(ENDED);

    await userEvent.click(screen.getByRole('link', { name: 'go /welcome' }));

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.queryByText(ENDED)).not.toBeInTheDocument();
  });

  it('is not assumed when a later check merely fails: the page stays', async () => {
    stubApi({ [ME]: [userReply(USER), serverError] });
    const { client } = renderApp('/welcome');
    await heading('Welcome, Anna Kovacs');
    await act(() => client.invalidateQueries({ queryKey: SESSION_QUERY_KEY }));
    expect(screen.getByRole('heading', { level: 1, name: 'Welcome, Anna Kovacs' })).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
});
