import { screen } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  ADMIN,
  ADMIN_DETAIL,
  ADMIN_ROW,
  ANNA_DETAIL,
  ME,
  USERS,
  cancelResetRoute,
  detailReply,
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

const TOKEN = 'Q4mZ8vL2kR9sT1wA';
const LINK = `https://localhost:3443/reset#${TOKEN}`;
const GIVE = 'Give this link to the user. It is shown once and will not be shown again after you leave this page.';
const CREATE_ERROR = 'The reset link could not be created. Nothing was changed. Try again.';
const ENDED = 'Your session has ended. Log in again.';
const GENERIC = 'Something went wrong. Check your connection and try again.';
const COPIED = 'Link copied.';
const NOT_COPIED = 'The link could not be copied. Select it and copy it yourself.';
const OPEN = { ...ANNA_DETAIL, resetOpen: true };

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const button = (name: string) => screen.getByRole('button', { name });
const linkBox = () => screen.getByRole('textbox', { name: 'Reset link' });

function setup(routes: Record<string, Handler | Handler[]> = {}, userId = 7) {
  const api = stubApi({
    [ME]: userReply(ADMIN),
    [userRoute(7)]: detailReply(ANNA_DETAIL),
    [userRoute(1)]: detailReply(ADMIN_DETAIL),
    [startResetRoute(7)]: linkReply(LINK),
    [startResetRoute(1)]: linkReply(LINK),
    ...routes,
  });
  const view = renderApp(`/admin/users/${userId}`, ['/admin', '/welcome']);
  return { api, user: userEvent.setup(), ...view };
}

async function start(user: UserEvent, label = 'Start password reset') {
  await user.click(await screen.findByRole('button', { name: label }));
}

async function startedLink(routes: Record<string, Handler | Handler[]> = {}, userId = 7) {
  const view = setup(routes, userId);
  await start(view.user);
  await heading('Reset link ready');
  return view;
}

describe('reset link panel (S10)', () => {
  it('is busy while the link is made', async () => {
    const held = heldReply(linkReply(LINK));
    const { user } = setup({ [startResetRoute(7)]: held.handler });
    await start(user);

    expect(await heading('Creating reset link')).toHaveFocus();
    expect(screen.getByText('For Anna Kovacs (anna.k).')).toBeInTheDocument();
    expect(button('Copy link')).toBeDisabled();
    // Cancelling before the start has answered could reach the server first.
    expect(button('Cancel reset')).toBeDisabled();
    expect(screen.getByRole('main').querySelector('[aria-busy="true"]')).not.toBeNull();

    held.release();
    expect(await heading('Reset link ready')).toHaveFocus();
  });

  it('shows the one-time link with "Copy link" and "Cancel reset" (AC-013, AC-061)', async () => {
    const { api, client } = await startedLink();
    expect(linkBox()).toHaveTextContent(LINK);
    expect(linkBox()).toHaveAttribute('aria-readonly', 'true');
    expect(linkBox()).toHaveAttribute('tabindex', '0');
    expect(screen.getByText("For Anna Kovacs (anna.k). All of this user's sessions have ended.")).toBeInTheDocument();
    expect(screen.getByText(GIVE)).toBeInTheDocument();
    expect(button('Copy link')).toBeEnabled();
    expect(button('Cancel reset')).toBeEnabled();
    expect(api.count(startResetRoute(7))).toBe(1);
    expect(api.count(ME)).toBe(1);
    const cached = client.getQueryCache().getAll();
    expect(JSON.stringify(cached.map((query): unknown => query.state.data))).not.toContain(TOKEN);
  });

  it('is started again with "Start new reset", and the link is gone once the page is left', async () => {
    const { user, client } = setup({ [userRoute(7)]: detailReply(OPEN), [USERS]: usersReply(ADMIN_ROW) });
    await start(user, 'Start new reset');
    expect(await heading('Reset link ready')).toBeInTheDocument();

    await user.click(screen.getByRole('link', { name: 'go /admin' }));
    await heading('Users');
    expect(screen.queryByText(LINK)).not.toBeInTheDocument();
    await vi.waitFor(() => expect(client.getMutationCache().getAll()).toHaveLength(0));
  });

  it('"Cancel reset" cancels, then shows the user again with no link', async () => {
    const { api, user } = await startedLink({ [cancelResetRoute(7)]: noContent });
    await user.click(button('Cancel reset'));
    expect(await heading('Anna Kovacs')).toBeInTheDocument();
    expect(button('Start password reset')).toBeEnabled();
    expect(screen.queryByText(LINK)).not.toBeInTheDocument();
    expect(api.count(cancelResetRoute(7))).toBe(1);
    await vi.waitFor(() => expect(api.count(userRoute(7))).toBe(2));
  });

  it('keeps the link on screen when cancelling fails', async () => {
    const { user } = await startedLink({ [cancelResetRoute(7)]: serverError });
    await user.click(button('Cancel reset'));
    expect(await screen.findByRole('alert')).toHaveTextContent(GENERIC);
    expect(linkBox()).toHaveTextContent(LINK);
    expect(button('Cancel reset')).toBeEnabled();
  });

  it.each([
    ['a server failure', serverError],
    ['a network failure', offline],
  ])('shows the create error on %s, and Try again makes the link', async (_name, reply) => {
    const { user } = setup({ [startResetRoute(7)]: [reply, linkReply(LINK)] });
    await start(user);
    expect(await heading('Reset link')).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent(CREATE_ERROR);
    expect(screen.getByText('For Anna Kovacs (anna.k).')).toBeInTheDocument();

    await user.click(button('Try again'));

    expect(await heading('Reset link ready')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('"Back to user" returns from the create error and loads the user again', async () => {
    const { api, user } = setup({ [startResetRoute(7)]: serverError });
    await start(user);
    await user.click(await screen.findByRole('button', { name: 'Back to user' }));
    expect(await heading('Anna Kovacs')).toBeInTheDocument();
    expect(button('Start password reset')).toBeEnabled();
    await vi.waitFor(() => expect(api.count(userRoute(7))).toBe(2));
  });

  it('does not weaken the session check for another user: coming back to the window still checks', async () => {
    const { api } = await startedLink({ [ME]: [userReply(ADMIN), noSession] });
    await returnToWindow();
    expect(api.count(ME)).toBe(2);
    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
  });
});

describe('"Copy link"', () => {
  afterEach(() => {
    window.getSelection()?.removeAllRanges();
  });

  it('puts the link on the clipboard and says so', async () => {
    const { user } = await startedLink();
    await user.click(button('Copy link'));
    expect(await screen.findByText(COPIED)).toBeInTheDocument();
    await expect(navigator.clipboard.readText()).resolves.toBe(LINK);
  });

  it.each([
    [
      'refuses',
      () => {
        vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new DOMException('no', 'NotAllowedError'));
      },
    ],
    [
      'is not available (plain HTTP on the LAN)',
      () => {
        Object.defineProperty(navigator, 'clipboard', { value: undefined, configurable: true });
      },
    ],
  ])('selects the link and says what to do when the clipboard %s', async (_name, breakClipboard) => {
    const { user } = await startedLink();
    breakClipboard();
    await user.click(button('Copy link'));

    expect(await screen.findByRole('alert')).toHaveTextContent(NOT_COPIED);
    expect(window.getSelection()?.toString()).toBe(LINK);
    expect(linkBox()).toHaveTextContent(LINK);
    expect(screen.queryByText(COPIED)).not.toBeInTheDocument();
  });
});

describe("a reset of the admin's own account (REQ-068, AC-056)", () => {
  /** The first answer opens the page, the second precedes the start; then the session is gone. */
  const endsAfterStart = [userReply(ADMIN), userReply(ADMIN), noSession];

  it('keeps the link on screen when the admin switches window to paste it and comes back', async () => {
    const { api, user } = await startedLink({ [ME]: endsAfterStart }, 1);
    const checks = api.count(ME);

    await user.click(button('Copy link'));
    await returnToWindow();
    await returnToWindow();

    expect(linkBox()).toHaveTextContent(LINK);
    expect(screen.getByRole('heading', { level: 1, name: 'Reset link ready' })).toBeInTheDocument();
    expect(api.count(ME)).toBe(checks);
  });

  it('waits for a session check already under way, so its answer cannot remove the link', async () => {
    const held = heldReply(userReply(ADMIN));
    const { api, user } = setup({ [ME]: [userReply(ADMIN), held.handler, noSession] }, 1);
    await screen.findByRole('button', { name: 'Start password reset' });
    await returnToWindow();
    expect(api.count(ME)).toBe(2);

    await start(user);
    await settle();
    expect(api.count(startResetRoute(1))).toBe(0);

    held.release();
    expect(await heading('Reset link ready')).toBeInTheDocument();
    expect(api.count(ME)).toBe(2);
  });

  it("sends the admin's next action, Cancel reset, to the login page with the notice", async () => {
    const { user, client } = await startedLink({ [ME]: endsAfterStart, [cancelResetRoute(1)]: noSession }, 1);
    await returnToWindow();
    await user.click(button('Cancel reset'));

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
    expect(screen.queryByText(LINK)).not.toBeInTheDocument();
    await vi.waitFor(() => expect(client.getMutationCache().getAll()).toHaveLength(0));
  });

  it.each(['/admin', '/welcome'])('does the same when the next action is moving to %s', async (to) => {
    const { user } = await startedLink({ [ME]: endsAfterStart, [USERS]: noSession }, 1);
    await user.click(screen.getByRole('link', { name: `go ${to}` }));

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
    expect(screen.queryByText(LINK)).not.toBeInTheDocument();
  });

  it('checks the session on window focus again once the admin has moved on', async () => {
    const { api, user } = await startedLink({ [ME]: endsAfterStart, [USERS]: usersReply(ADMIN_ROW) }, 1);
    await user.click(screen.getByRole('link', { name: 'go /admin' }));
    await heading('Users');
    await returnToWindow();

    expect(api.count(ME)).toBe(3);
    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
  });

  it('checks the session on window focus again when the link could not be created', async () => {
    const { api, user } = setup({ [ME]: endsAfterStart, [startResetRoute(1)]: serverError }, 1);
    await start(user);
    await screen.findByRole('alert');

    await returnToWindow();

    expect(api.count(ME)).toBe(3);
    expect(await heading('Log in')).toBeInTheDocument();
  });

  it('shows no link when the session had already ended', async () => {
    const { user } = setup({ [ME]: [userReply(ADMIN), noSession], [startResetRoute(1)]: noSession }, 1);
    await start(user);
    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
  });
});
