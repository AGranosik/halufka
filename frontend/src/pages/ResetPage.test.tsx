import { act, screen } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import {
  ME,
  RESET_CHECK,
  RESET_COMPLETE,
  errorReply,
  heldReply,
  noContent,
  offline,
  serverError,
  stubApi,
  type Handler,
} from '../test/api';
import { returnToWindow } from '../test/browser';
import { renderApp } from '../test/renderApp';

const TOKEN = 'k3Ff9_reset-token';
const LEAD = 'Enter the login, name and surname of the account. Letter case and accents do not matter.';
const WRONG = 'The details you entered do not match.';
const TOO_MANY = 'Too many attempts. Try again later.';
const GENERIC = 'Something went wrong. Check your connection and try again.';
const HINT = '8 to 128 characters, no spaces. It must differ from your current password.';
const RULE = 'Use 8 to 128 characters with no spaces.';
const SAME = 'Choose a password different from your current one.';
const NOT_VALID_LEAD = 'The link was used, cancelled or replaced. Ask an administrator for a new link.';
const CHANGED = 'Your password has been changed. Log in with your new password.';

const IDENTITY = { login: 'anna.k', name: 'Anna', surname: 'Kovacs' };
const CHECKED = { token: TOKEN, ...IDENTITY };
const COMPLETED = { token: TOKEN, password: 'newsecret1', ...IDENTITY };

const gone = errorReply(404, 'not_found');
const mismatch = errorReply(401, 'invalid_credentials');
const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const identityHeading = () => heading('Confirm your identity');
const passwordHeading = () => heading('Choose a new password');
const notValidHeading = () => heading('This link is not valid');
const continueButton = () => screen.getByRole('button', { name: 'Continue' });
const saveButton = () => screen.getByRole('button', { name: 'Save new password' });
const newPassword = () => screen.getByLabelText('New password');

type Replies = { check?: Handler | Handler[]; complete?: Handler | Handler[] };

function setup({ check = noContent, complete = noContent }: Replies = {}, entry = `/reset#${TOKEN}`) {
  const api = stubApi({ [RESET_CHECK]: check, [RESET_COMPLETE]: complete });
  const view = renderApp(entry, ['/reset#second-token']);
  return { api, user: userEvent.setup(), ...view };
}

async function confirmIdentity(user: UserEvent) {
  await user.type(screen.getByLabelText('Login'), IDENTITY.login);
  await user.type(screen.getByLabelText('Name'), IDENTITY.name);
  await user.type(screen.getByLabelText('Surname'), IDENTITY.surname);
  await user.click(continueButton());
}

async function reachPasswordStep(user: UserEvent) {
  await confirmIdentity(user);
  await passwordHeading();
}

async function save(user: UserEvent, password = 'newsecret1') {
  await user.type(newPassword(), password);
  await user.click(saveButton());
}

describe('reset page: identity check (S4)', () => {
  it('is public: one window for login, name and surname, with no session check', async () => {
    const { api } = setup();
    expect(screen.getByRole('heading', { level: 1, name: 'Confirm your identity' })).toBeInTheDocument();
    expect(screen.getByText(LEAD)).toBeInTheDocument();
    expect(screen.getByLabelText('Login')).toHaveAttribute('autocomplete', 'username');
    expect(screen.getByLabelText('Name')).toHaveAttribute('autocomplete', 'given-name');
    expect(screen.getByLabelText('Surname')).toHaveAttribute('autocomplete', 'family-name');
    expect(screen.queryByLabelText(/password/i)).not.toBeInTheDocument();
    await returnToWindow();
    expect(api.count(ME)).toBe(0);
    expect(api.count(RESET_CHECK)).toBe(0);
  });

  it('is busy while checking, sends the token from the fragment in the body, then asks for the password', async () => {
    const held = heldReply(noContent);
    const { api, user } = setup({ check: held.handler });
    await confirmIdentity(user);

    const busy = await screen.findByRole('button', { name: 'Checking…' });
    expect(busy).toBeDisabled();
    expect(screen.getByLabelText('Login')).toBeDisabled();
    expect(screen.getByLabelText('Name')).toBeDisabled();
    expect(screen.getByLabelText('Surname')).toBeDisabled();

    held.release();
    expect(await passwordHeading()).toBeInTheDocument();
    // The route key is the exact path, so the token is in no path; it is in the body.
    expect(api.bodies(RESET_CHECK)).toEqual([CHECKED]);
    expect(newPassword()).toHaveFocus();
  });

  it('on 401 shows the mismatch message, stays, keeps the values and focuses the login', async () => {
    const { user } = setup({ check: mismatch });
    await confirmIdentity(user);
    expect(await screen.findByRole('alert')).toHaveTextContent(WRONG);
    expect(screen.getByLabelText('Login')).toHaveValue('anna.k');
    expect(screen.getByLabelText('Name')).toHaveValue('Anna');
    expect(screen.getByLabelText('Surname')).toHaveValue('Kovacs');
    expect(screen.getByLabelText('Login')).toHaveFocus();
    expect(continueButton()).toBeEnabled();
    expect(screen.queryByText(/server text/)).not.toBeInTheDocument();
  });

  it('on 404 shows the link-not-valid view, whose control leads to the login page without a notice', async () => {
    const { user } = setup({ check: gone });
    await confirmIdentity(user);

    expect(await notValidHeading()).toHaveFocus();
    expect(screen.getByText(NOT_VALID_LEAD)).toBeInTheDocument();
    expect(screen.queryByRole('textbox')).not.toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();

    await user.click(screen.getByRole('link', { name: 'Go to log in' }));
    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });

  it.each(['/reset', '/reset#'])('treats %s, with no token, as a link that is not valid and sends nothing', (path) => {
    const { api } = setup({}, path);
    expect(screen.getByRole('heading', { level: 1, name: 'This link is not valid' })).toBeInTheDocument();
    expect(api.count(RESET_CHECK)).toBe(0);
  });

  it('on 429 disables the form until the Retry-After window ends, with no countdown', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    stubApi({ [RESET_CHECK]: errorReply(429, 'rate_limited', { 'Retry-After': '120' }) });
    renderApp(`/reset#${TOKEN}`);
    await confirmIdentity(userEvent.setup({ advanceTimers: vi.advanceTimersByTime }));

    expect(await screen.findByRole('alert')).toHaveTextContent(TOO_MANY);
    expect(continueButton()).toBeDisabled();
    expect(screen.getByLabelText('Login')).toBeDisabled();
    expect(screen.queryByText(/second|minute|120/)).not.toBeInTheDocument();

    await act(() => vi.advanceTimersByTimeAsync(100_000));
    expect(continueButton()).toBeDisabled();
    await act(() => vi.advanceTimersByTimeAsync(21_000));
    expect(continueButton()).toBeEnabled();
    expect(screen.getByLabelText('Login')).toHaveValue('anna.k');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it.each([
    ['a 500', serverError],
    ['a network failure', offline],
    ['a refused origin (403)', errorReply(403, 'origin_forbidden')],
    ['an HTML 404 from a proxy', () => new Response('<html></html>', { status: 404 })],
  ])('on %s shows the generic error, and Try again sends the same details', async (_name, reply) => {
    const { api, user } = setup({ check: [reply, noContent] });
    await confirmIdentity(user);
    expect(await screen.findByRole('alert')).toHaveTextContent(GENERIC);
    const retry = screen.getByRole('button', { name: 'Try again' });
    expect(retry).toHaveFocus();

    await user.click(retry);

    expect(await passwordHeading()).toBeInTheDocument();
    expect(api.bodies(RESET_CHECK)).toEqual([CHECKED, CHECKED]);
  });

  it('starts over with the new token when another link is opened on the page', async () => {
    const { api, user } = setup({ check: [gone, noContent] });
    await confirmIdentity(user);
    await notValidHeading();

    await user.click(screen.getByRole('link', { name: 'go /reset#second-token' }));
    expect(await identityHeading()).toBeInTheDocument();
    expect(screen.getByLabelText('Login')).toHaveValue('');
    await reachPasswordStep(user);
    expect(api.bodies(RESET_CHECK)[1]).toEqual({ ...CHECKED, token: 'second-token' });
  });
});

describe('reset page: new password (S5)', () => {
  it('has one password field with its hint', async () => {
    const { user } = setup();
    await reachPasswordStep(user);
    expect(newPassword()).toHaveAttribute('type', 'password');
    expect(newPassword()).toHaveAttribute('autocomplete', 'new-password');
    expect(newPassword()).toHaveAccessibleDescription(HINT);
    expect(screen.getByRole('button', { name: 'Show new password' })).toBeInTheDocument();
    expect(screen.queryByLabelText('Login')).not.toBeInTheDocument();
  });

  it.each([
    ['too short', 'short12'],
    ['too long', 'x'.repeat(129)],
    ['with a space', 'new secret1'],
  ])('rejects a password %s before sending, and clears the error on edit', async (_name, password) => {
    const { api, user } = setup();
    await reachPasswordStep(user);
    await save(user, password);

    expect(newPassword()).toHaveAccessibleDescription(`${HINT} ${RULE}`);
    expect(newPassword()).toHaveAttribute('aria-invalid', 'true');
    expect(newPassword()).toHaveValue(password);
    expect(newPassword()).toHaveFocus();
    expect(api.count(RESET_COMPLETE)).toBe(0);

    await user.type(newPassword(), 'a');
    expect(newPassword()).not.toHaveAttribute('aria-invalid');
  });

  it('shows the same-as-current text for a 400, which names no field, and keeps the value', async () => {
    const { user } = setup({ complete: errorReply(400, 'validation_failed') });
    await reachPasswordStep(user);
    await save(user);

    expect(await screen.findByText(SAME)).toBeInTheDocument();
    expect(newPassword()).toHaveAccessibleDescription(`${HINT} ${SAME}`);
    expect(newPassword()).toHaveAttribute('aria-invalid', 'true');
    expect(newPassword()).toHaveValue('newsecret1');
    expect(newPassword()).toHaveFocus();
    expect(screen.queryByText(/server text/)).not.toBeInTheDocument();

    await user.type(newPassword(), '2');
    expect(screen.queryByText(SAME)).not.toBeInTheDocument();
    expect(saveButton()).toBeEnabled();
  });

  it('is busy while saving, then goes to the login page with the password-changed notice', async () => {
    const held = heldReply(noContent);
    const { api, user, client } = setup({ complete: held.handler });
    await reachPasswordStep(user);
    await save(user);

    const busy = await screen.findByRole('button', { name: 'Saving…' });
    expect(busy).toBeDisabled();
    expect(newPassword()).toBeDisabled();

    held.release();
    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(CHANGED);
    expect(api.bodies(RESET_COMPLETE)).toEqual([COMPLETED]);
    // Neither the password nor the token is kept once the page is left.
    await vi.waitFor(() => expect(client.getMutationCache().getAll()).toHaveLength(0));
  });

  it('shows link-not-valid when the link was replaced while the user was typing (REQ-049)', async () => {
    const { user } = setup({ complete: gone });
    await reachPasswordStep(user);
    await save(user);
    expect(await notValidHeading()).toBeInTheDocument();
    expect(screen.queryByLabelText('New password')).not.toBeInTheDocument();
  });

  it('goes back to the identity step, with the values and the message, on a 401', async () => {
    const { user } = setup({ complete: mismatch });
    await reachPasswordStep(user);
    await save(user);

    expect(await identityHeading()).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent(WRONG);
    expect(screen.getByLabelText('Login')).toHaveValue('anna.k');

    await user.click(continueButton());
    expect(await passwordHeading()).toBeInTheDocument();
    expect(newPassword()).toHaveValue('');
  });

  it('on 429 disables the form until the window ends', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    stubApi({ [RESET_CHECK]: noContent, [RESET_COMPLETE]: errorReply(429, 'rate_limited', { 'Retry-After': '60' }) });
    renderApp(`/reset#${TOKEN}`);
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await reachPasswordStep(user);
    await save(user);

    expect(await screen.findByRole('alert')).toHaveTextContent(TOO_MANY);
    expect(saveButton()).toBeDisabled();
    expect(newPassword()).toBeDisabled();
    await act(() => vi.advanceTimersByTimeAsync(61_000));
    expect(saveButton()).toBeEnabled();
    expect(newPassword()).toHaveValue('newsecret1');
  });

  it('on a server failure shows the generic error, and Try again sends the same password', async () => {
    const { api, user } = setup({ complete: [serverError, noContent] });
    await reachPasswordStep(user);
    await save(user);
    expect(await screen.findByRole('alert')).toHaveTextContent(GENERIC);

    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await heading('Log in')).toBeInTheDocument();
    expect(api.bodies(RESET_COMPLETE)).toEqual([COMPLETED, COMPLETED]);
  });
});
