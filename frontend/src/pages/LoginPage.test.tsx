import { act, screen, waitFor } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import {
  ADMIN,
  LOGIN,
  ME,
  USER,
  errorReply,
  heldReply,
  offline,
  serverError,
  stubApi,
  userReply,
  type Handler,
} from '../test/api';
import { renderApp } from '../test/renderApp';

const WRONG = 'The details you entered do not match.';
const TOO_MANY = 'Too many attempts. Try again later.';
const GENERIC = 'Something went wrong. Check your connection and try again.';

const loginField = () => screen.getByLabelText('Login');
const passwordField = () => screen.getByLabelText('Password');
const submitButton = () => screen.getByRole('button', { name: 'Log in' });
const welcome = (name = 'Welcome, Anna Kovacs') => screen.findByRole('heading', { level: 1, name });

async function fillAndSubmit(user: UserEvent) {
  await user.type(loginField(), 'anna.k');
  await user.type(passwordField(), 'secret123');
  await user.click(submitButton());
}

function setup(...replies: Handler[]) {
  const api = stubApi({ [LOGIN]: replies, [ME]: userReply(USER) });
  const view = renderApp('/login');
  return { api, user: userEvent.setup(), ...view };
}

describe('login page (S1)', () => {
  it('shows the form with no helper text and no notice, and asks nothing of the API', () => {
    const { api } = setup();
    expect(screen.getByRole('heading', { level: 1, name: 'Log in' })).toBeInTheDocument();
    expect(loginField()).toHaveAttribute('autocomplete', 'username');
    expect(passwordField()).toHaveAttribute('type', 'password');
    expect(passwordField()).toHaveAttribute('autocomplete', 'current-password');
    expect(submitButton()).toBeEnabled();
    expect(screen.getByText(/No account yet\?/)).toBeInTheDocument();
    expect(screen.queryByText(/forgot/i)).not.toBeInTheDocument();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(api.count(ME)).toBe(0);
  });

  it('goes to the register page from the foot link', async () => {
    const { user } = setup();
    await user.click(screen.getByRole('link', { name: 'Create an account' }));
    expect(screen.getByRole('heading', { level: 1, name: 'Create an account' })).toBeInTheDocument();
  });

  it('shows and hides the password', async () => {
    const { user } = setup();
    await user.click(screen.getByRole('button', { name: 'Show password' }));
    expect(passwordField()).toHaveAttribute('type', 'text');
    const hide = screen.getByRole('button', { name: 'Hide password' });
    expect(hide).toHaveTextContent('Hide');
    await user.click(hide);
    expect(passwordField()).toHaveAttribute('type', 'password');
    expect(screen.getByRole('button', { name: 'Show password' })).toHaveTextContent('Show');
  });

  it('is busy while logging in, then shows the welcome page', async () => {
    const held = heldReply(userReply(USER));
    const { api, user } = setup(held.handler);
    await fillAndSubmit(user);

    const busy = await screen.findByRole('button', { name: 'Logging in…' });
    expect(busy).toBeDisabled();
    expect(loginField()).toBeDisabled();
    expect(passwordField()).toBeDisabled();

    held.release();
    expect(await welcome()).toBeInTheDocument();
    expect(api.bodies(LOGIN)).toEqual([{ login: 'anna.k', password: 'secret123' }]);
  });

  it('keeps no password in the query client after logging in', async () => {
    const { user, client } = setup(userReply(USER));
    await fillAndSubmit(user);
    await welcome();
    expect(client.getMutationCache().getAll()).toHaveLength(0);
  });

  it('on 401 shows the message, keeps the login, clears and focuses the password', async () => {
    const { user } = setup(errorReply(401, 'invalid_credentials'));
    await fillAndSubmit(user);
    expect(await screen.findByRole('alert')).toHaveTextContent(WRONG);
    expect(loginField()).toHaveValue('anna.k');
    expect(passwordField()).toHaveValue('');
    expect(passwordField()).toHaveFocus();
    expect(submitButton()).toBeEnabled();
    expect(screen.queryByText(/server text/)).not.toBeInTheDocument();
  });

  it('moves the focus back to the password after a second 401', async () => {
    const { user } = setup(errorReply(401, 'invalid_credentials'));
    await fillAndSubmit(user);
    await screen.findByRole('alert');
    await user.type(passwordField(), 'secret999');
    await user.click(submitButton());
    await screen.findByRole('alert');
    await waitFor(() => expect(passwordField()).toHaveValue(''));
    expect(passwordField()).toHaveFocus();
  });

  it('on 429 disables the form until the Retry-After window ends, with no countdown', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    stubApi({ [LOGIN]: errorReply(429, 'rate_limited', { 'Retry-After': '120' }) });
    renderApp('/login');
    await fillAndSubmit(userEvent.setup({ advanceTimers: vi.advanceTimersByTime }));

    expect(await screen.findByRole('alert')).toHaveTextContent(TOO_MANY);
    expect(submitButton()).toBeDisabled();
    expect(loginField()).toBeDisabled();
    expect(passwordField()).toBeDisabled();
    expect(screen.queryByText(/second|minute|120/)).not.toBeInTheDocument();

    await act(() => vi.advanceTimersByTimeAsync(100_000));
    expect(submitButton()).toBeDisabled();

    await act(() => vi.advanceTimersByTimeAsync(21_000));
    expect(submitButton()).toBeEnabled();
    expect(loginField()).toHaveValue('anna.k');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('on 429 without Retry-After waits for the full 15 minute window', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    stubApi({ [LOGIN]: errorReply(429, 'rate_limited') });
    renderApp('/login');
    await fillAndSubmit(userEvent.setup({ advanceTimers: vi.advanceTimersByTime }));
    await screen.findByRole('alert');

    await act(() => vi.advanceTimersByTimeAsync(14 * 60_000));
    expect(submitButton()).toBeDisabled();
    await act(() => vi.advanceTimersByTimeAsync(61_000));
    expect(submitButton()).toBeEnabled();
  });

  it.each([
    ['a 500', serverError],
    ['a network failure', offline],
    ['a refused origin (403)', errorReply(403, 'origin_forbidden')],
    ['an HTML 502', () => new Response('<html></html>', { status: 502 })],
  ])('on %s shows the generic error, and Try again sends the same details', async (_name, reply) => {
    const { api, user } = setup(reply, userReply(USER));
    await fillAndSubmit(user);
    expect(await screen.findByRole('alert')).toHaveTextContent(GENERIC);
    expect(screen.queryByText(/server text/)).not.toBeInTheDocument();
    const retry = screen.getByRole('button', { name: 'Try again' });
    expect(retry).toHaveFocus();

    await user.click(retry);

    expect(await welcome()).toBeInTheDocument();
    const body = { login: 'anna.k', password: 'secret123' };
    expect(api.bodies(LOGIN)).toEqual([body, body]);
  });

  it('applies the 401 handling to a retried request too', async () => {
    const { user } = setup(serverError, errorReply(401, 'invalid_credentials'));
    await fillAndSubmit(user);
    await user.click(await screen.findByRole('button', { name: 'Try again' }));
    expect(await screen.findByText(WRONG)).toBeInTheDocument();
    expect(loginField()).toHaveValue('anna.k');
    expect(passwordField()).toHaveValue('');
  });

  it('shows the password-changed notice, and removes it on the next attempt', async () => {
    stubApi({ [LOGIN]: errorReply(401, 'invalid_credentials') });
    renderApp({ pathname: '/login', state: { notice: 'password-changed' } });
    expect(screen.getByRole('status')).toHaveTextContent(
      'Your password has been changed. Log in with your new password.',
    );
    await fillAndSubmit(userEvent.setup());
    await screen.findByRole('alert');
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });

  it.each([null, 'session-ended', { notice: 'other' }])('ignores unknown navigation state %j', (state) => {
    stubApi({});
    renderApp({ pathname: '/login', state });
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });

  it('lets a non-admin who was turned away from /admin log in as the admin', async () => {
    stubApi({ [ME]: [userReply(USER), userReply(ADMIN)], [LOGIN]: userReply(ADMIN) });
    const { client } = renderApp('/admin', ['/admin']);
    await screen.findByRole('heading', { level: 1, name: 'Log in' });
    client.setQueryData(['private'], 'of the first user');
    const user = userEvent.setup();

    await fillAndSubmit(user);
    await welcome('Welcome, Peter Hall');
    expect(client.getQueryData(['private'])).toBeUndefined();

    await user.click(screen.getByRole('link', { name: 'go /admin' }));
    expect(await screen.findByRole('heading', { level: 1, name: 'Users' })).toBeInTheDocument();
  });
});
