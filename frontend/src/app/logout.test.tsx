import { screen } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import {
  ADMIN,
  ADMIN_DETAIL,
  ADMIN_ROW,
  LOGOUT,
  ME,
  USER,
  USERS,
  detailReply,
  errorReply,
  heldReply,
  linkReply,
  noContent,
  noSession,
  offline,
  serverError,
  startResetRoute,
  stubApi,
  userReply,
  userRoute,
  usersReply,
  type Handler,
} from '../test/api';
import { returnToWindow, settle } from '../test/browser';
import { renderApp } from '../test/renderApp';

const ENDED = 'Your session has ended. Log in again.';
const GENERIC = 'Something went wrong. Check your connection and try again.';
const LINK = 'https://localhost:3443/reset#Q4mZ8vL2kR9sT1wA';

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const logOutButton = () => screen.getByRole('button', { name: 'Log out' });

/** The login screen as a visitor sees it: no notice, no error, nothing of the old session. */
async function expectPlainLogin() {
  expect(await heading('Log in')).toBeInTheDocument();
  expect(screen.queryByText(ENDED)).not.toBeInTheDocument();
  expect(screen.queryByRole('status')).not.toBeInTheDocument();
  expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  expect(screen.queryByRole('button', { name: 'Log out' })).not.toBeInTheDocument();
}

async function expectEndedLogin() {
  expect(await heading('Log in')).toBeInTheDocument();
  expect(screen.getByRole('status')).toHaveTextContent(ENDED);
  expect(screen.queryByRole('button', { name: 'Log out' })).not.toBeInTheDocument();
}

function cachedData(client: ReturnType<typeof renderApp>['client']): string {
  return JSON.stringify(
    client
      .getQueryCache()
      .getAll()
      .map((query): unknown => query.state.data),
  );
}

async function onWelcome(routes: Record<string, Handler | Handler[]> = {}) {
  const api = stubApi({ [ME]: userReply(ADMIN), [LOGOUT]: noContent, ...routes });
  const view = renderApp('/welcome');
  await heading('Welcome, Peter Hall');
  return { api, user: userEvent.setup(), ...view };
}

describe("the user's own logout (REQ-014, AC-040)", () => {
  it('ends the session and shows the plain login screen, with no "session ended" notice', async () => {
    const { api, user, client } = await onWelcome();
    client.setQueryData(['admin', 'users'], ['secret']);

    await user.click(logOutButton());

    await expectPlainLogin();
    expect(api.count(LOGOUT)).toBe(1);
    expect(client.getQueryData(['admin', 'users'])).toBeUndefined();
    expect(cachedData(client)).not.toMatch(/Peter|secret/);
    await vi.waitFor(() => expect(client.getMutationCache().getAll()).toHaveLength(0));
  });

  it('cannot be sent twice while it is under way, also from another page', async () => {
    const held = heldReply(noContent);
    const { api, user } = await onWelcome({ [LOGOUT]: held.handler, [USERS]: usersReply(ADMIN_ROW) });
    await user.click(logOutButton());
    expect(logOutButton()).toBeDisabled();
    expect(logOutButton()).toHaveAttribute('aria-busy', 'true');

    await user.click(screen.getByRole('link', { name: 'Admin' }));
    await heading('Users');
    expect(logOutButton()).toBeDisabled();
    expect(api.count(LOGOUT)).toBe(1);

    held.release();
    await expectPlainLogin();
  });

  it('gives no notice later either: a protected route then leads to the plain login screen', async () => {
    stubApi({ [ME]: [userReply(USER), noSession], [LOGOUT]: noContent });
    renderApp('/welcome', ['/welcome']);
    await heading('Welcome, Anna Kovacs');
    await userEvent.click(logOutButton());
    await expectPlainLogin();

    await userEvent.click(screen.getByRole('link', { name: 'go /welcome' }));
    await settle();

    await expectPlainLogin();
  });

  it('does not let a request of the old session write its answer back', async () => {
    const held = heldReply(usersReply(ADMIN_ROW));
    stubApi({ [ME]: userReply(ADMIN), [USERS]: held.handler, [LOGOUT]: noContent });
    const { client } = renderApp('/admin');
    await heading('Users');

    await userEvent.click(logOutButton());
    await expectPlainLogin();
    held.release();
    await settle();

    expect(client.getQueryData(['admin', 'users'])).toBeUndefined();
    expect(cachedData(client)).not.toMatch(/peter/i);
  });

  it('gives no notice when the window is checked while the logout is under way', async () => {
    const held = heldReply(noContent);
    const { api, user } = await onWelcome({ [ME]: [userReply(ADMIN), noSession], [LOGOUT]: held.handler });
    await user.click(logOutButton());

    await returnToWindow();
    expect(api.count(ME)).toBe(2);
    expect(screen.getByRole('heading', { level: 1, name: 'Welcome, Peter Hall' })).toBeInTheDocument();

    held.release();
    await expectPlainLogin();
  });

  it('gives no notice when another request finds the session gone while it is under way', async () => {
    const held = heldReply(noContent);
    const { api, user } = await onWelcome({ [LOGOUT]: held.handler, [USERS]: noSession });
    await user.click(logOutButton());

    await user.click(screen.getByRole('link', { name: 'Admin' }));
    await settle();
    expect(api.count(USERS)).toBe(1);
    expect(screen.queryByText(ENDED)).not.toBeInTheDocument();

    held.release();
    await expectPlainLogin();
  });
});

describe('a logout that finds the session already gone (401)', () => {
  it('shows the "session ended" notice: that session ended without the user asking', async () => {
    const { user, client } = await onWelcome({ [LOGOUT]: noSession });
    client.setQueryData(['admin', 'users'], ['secret']);

    await user.click(logOutButton());

    await expectEndedLogin();
    expect(client.getQueryData(['admin', 'users'])).toBeUndefined();
    expect(cachedData(client)).not.toMatch(/Peter|secret/);
  });
});

describe('a logout that fails', () => {
  it.each([
    ['a network failure', offline],
    ['a server failure', serverError],
    ['a refused origin', errorReply(403, 'origin_forbidden')],
  ])('keeps the page and the session on %s, says so, and can be retried', async (_name, reply) => {
    const { api, user } = await onWelcome({ [LOGOUT]: [reply, noContent] });

    await user.click(logOutButton());

    expect(await screen.findByRole('alert')).toHaveTextContent(GENERIC);
    expect(screen.getByRole('heading', { level: 1, name: 'Welcome, Peter Hall' })).toBeInTheDocument();
    expect(logOutButton()).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Try again' })).toHaveFocus();

    await user.click(screen.getByRole('button', { name: 'Try again' }));

    await expectPlainLogin();
    expect(api.count(LOGOUT)).toBe(2);
  });

  it('still reports a session that ends afterwards', async () => {
    const { user } = await onWelcome({ [ME]: [userReply(ADMIN), noSession], [LOGOUT]: serverError });
    await user.click(logOutButton());
    await screen.findByRole('alert');

    await returnToWindow();

    await expectEndedLogin();
  });
});

describe("the header after a reset of the admin's own account (REQ-068, AC-056)", () => {
  /** The first answer opens the page, the second precedes the start; then the session is gone. */
  const endsAfterStart = [userReply(ADMIN), userReply(ADMIN), noSession];

  async function ownLink(routes: Record<string, Handler | Handler[]> = {}) {
    const api = stubApi({
      [ME]: endsAfterStart,
      [userRoute(1)]: detailReply(ADMIN_DETAIL),
      [startResetRoute(1)]: linkReply(LINK),
      [LOGOUT]: noSession,
      [USERS]: noSession,
      ...routes,
    });
    const view = renderApp('/admin/users/1');
    const user: UserEvent = userEvent.setup();
    await user.click(await screen.findByRole('button', { name: 'Start password reset' }));
    await heading('Reset link ready');
    await returnToWindow();
    expect(screen.getByText(LINK)).toBeInTheDocument();
    return { api, user, ...view };
  }

  it.each([
    ['button', 'Log out'],
    ['link', 'Admin'],
    ['link', 'halufka'],
  ] as const)('keeps the link until the %s "%s" is used, then shows the notice', async (role, name) => {
    const { user, client } = await ownLink();

    await user.click(screen.getByRole(role, { name }));

    await expectEndedLogin();
    expect(screen.queryByText(LINK)).not.toBeInTheDocument();
    expect(cachedData(client)).not.toMatch(/peter/i);
    await vi.waitFor(() => expect(client.getMutationCache().getAll()).toHaveLength(0));
  });

  it('keeps the link on screen when the logout cannot be sent', async () => {
    const { user } = await ownLink({ [LOGOUT]: [offline, noSession] });

    await user.click(logOutButton());

    expect(await screen.findByRole('alert')).toHaveTextContent(GENERIC);
    expect(screen.getByText(LINK)).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Try again' }));
    await expectEndedLogin();
  });
});
