import { act, screen } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { ME, REGISTER, USER, errorReply, heldReply, serverError, stubApi, userReply, type Handler } from '../test/api';
import { renderApp } from '../test/renderApp';

const GENERIC = 'Something went wrong. Check your connection and try again.';
const LOGIN_HINT = '5 to 30 letters, digits, dot, underscore or hyphen.';
const PASSWORD_HINT = '8 to 128 characters, no spaces.';
const NAME_HINT = '2 to 50 characters.';
const LOGIN_ERROR = 'Use 5 to 30 letters, digits, dot, underscore or hyphen.';
const PASSWORD_ERROR = 'Use 8 to 128 characters with no spaces.';
const NAME_ERROR = 'Use 2 to 50 letters, spaces, hyphens or apostrophes.';
const LOGIN_TAKEN = 'This login is already taken';
const NAME_TAKEN = 'This name and surname are already registered';

const LABELS = ['Login', 'Password', 'Name', 'Surname'] as const;
const field = (label: (typeof LABELS)[number]) => screen.getByLabelText(label);
const submitButton = () => screen.getByRole('button', { name: 'Create account' });
const welcome = () => screen.findByRole('heading', { level: 1, name: 'Welcome, Anna Kovacs' });
const BODY = { login: 'anna.k', password: 'secret123', name: 'Anna', surname: 'Kovacs' };

async function fill(user: UserEvent, values = BODY) {
  await user.type(field('Login'), values.login);
  await user.type(field('Password'), values.password);
  await user.type(field('Name'), values.name);
  await user.type(field('Surname'), values.surname);
}

function setup(...replies: Handler[]) {
  const api = stubApi({ [REGISTER]: replies, [ME]: userReply(USER) });
  const view = renderApp('/register');
  return { api, user: userEvent.setup(), ...view };
}

describe('register page (S2)', () => {
  it('has the four fields with their hints and no e-mail field (AC-001)', () => {
    setup();
    expect(screen.getByRole('heading', { level: 1, name: 'Create an account' })).toBeInTheDocument();
    expect(field('Login')).toHaveAccessibleDescription(LOGIN_HINT);
    expect(field('Login')).toHaveAttribute('autocomplete', 'username');
    expect(field('Password')).toHaveAccessibleDescription(PASSWORD_HINT);
    expect(field('Password')).toHaveAttribute('type', 'password');
    expect(field('Password')).toHaveAttribute('autocomplete', 'new-password');
    expect(field('Name')).toHaveAccessibleDescription(NAME_HINT);
    expect(field('Name')).toHaveAttribute('autocomplete', 'given-name');
    expect(field('Surname')).toHaveAccessibleDescription(NAME_HINT);
    expect(field('Surname')).toHaveAttribute('autocomplete', 'family-name');
    expect(screen.queryByLabelText(/mail/i)).not.toBeInTheDocument();
    expect(screen.getByText(/Already have an account\?/)).toBeInTheDocument();
  });

  it('goes to the login page from the foot link', async () => {
    const { user } = setup();
    await user.click(screen.getByRole('link', { name: 'Log in' }));
    expect(screen.getByRole('heading', { level: 1, name: 'Log in' })).toBeInTheDocument();
  });

  it('shows an error on each broken field, focuses the first and sends nothing', async () => {
    const { api, user } = setup();
    await user.click(submitButton());
    expect(field('Login')).toHaveAccessibleDescription(`${LOGIN_HINT} ${LOGIN_ERROR}`);
    expect(field('Password')).toHaveAccessibleDescription(`${PASSWORD_HINT} ${PASSWORD_ERROR}`);
    expect(field('Name')).toHaveAccessibleDescription(`${NAME_HINT} ${NAME_ERROR}`);
    expect(field('Surname')).toHaveAccessibleDescription(`${NAME_HINT} ${NAME_ERROR}`);
    for (const label of LABELS) expect(field(label)).toHaveAttribute('aria-invalid', 'true');
    expect(field('Login')).toHaveFocus();
    expect(api.count(REGISTER)).toBe(0);
  });

  it('keeps the values, marks only the broken field, and clears its error on edit', async () => {
    const { user } = setup();
    await fill(user, { ...BODY, name: 'A' });
    await user.click(submitButton());
    expect(field('Name')).toHaveAttribute('aria-invalid', 'true');
    expect(field('Name')).toHaveFocus();
    expect(field('Login')).not.toHaveAttribute('aria-invalid');
    expect(field('Surname')).toHaveValue('Kovacs');

    await user.type(field('Name'), 'n');
    expect(field('Name')).not.toHaveAttribute('aria-invalid');
    expect(screen.queryByText(NAME_ERROR)).not.toBeInTheDocument();
  });

  it('sends the normalised names, is busy meanwhile, then shows the welcome page', async () => {
    const held = heldReply(userReply(USER, 201));
    const { api, user } = setup(held.handler);
    await fill(user, { ...BODY, name: '  Anna ', surname: 'O’Neil' });
    await user.click(submitButton());

    expect(await screen.findByRole('button', { name: 'Creating account…' })).toBeDisabled();
    for (const label of LABELS) expect(field(label)).toBeDisabled();

    held.release();
    expect(await welcome()).toBeInTheDocument();
    expect(api.bodies(REGISTER)).toEqual([{ ...BODY, surname: "O'Neil" }]);
  });

  it('on 409 login_taken marks the login field until the login is edited', async () => {
    const { user } = setup(errorReply(409, 'login_taken'));
    await fill(user);
    await user.click(submitButton());
    expect(await screen.findByText(LOGIN_TAKEN)).toBeInTheDocument();
    expect(field('Login')).toHaveAttribute('aria-invalid', 'true');
    expect(field('Login')).toHaveFocus();
    expect(field('Password')).toHaveValue('secret123');
    expect(screen.queryByText(/server text/)).not.toBeInTheDocument();

    await user.type(field('Name'), 'a');
    expect(screen.getByText(LOGIN_TAKEN)).toBeInTheDocument();
    await user.type(field('Login'), '2');
    expect(screen.queryByText(LOGIN_TAKEN)).not.toBeInTheDocument();
  });

  it.each(['Name', 'Surname'] as const)(
    'on 409 name_taken marks the name field until the %s is edited',
    async (edited) => {
      const { user } = setup(errorReply(409, 'name_taken'));
      await fill(user);
      await user.click(submitButton());
      expect(await screen.findByText(NAME_TAKEN)).toBeInTheDocument();
      expect(field('Name')).toHaveAttribute('aria-invalid', 'true');
      expect(field('Name')).toHaveFocus();
      expect(field('Login')).toHaveValue('anna.k');

      await user.type(field('Login'), '2');
      expect(screen.getByText(NAME_TAKEN)).toBeInTheDocument();
      await user.type(field(edited), 'a');
      expect(screen.queryByText(NAME_TAKEN)).not.toBeInTheDocument();
    },
  );

  it('on 429 disables the form until the window ends', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    stubApi({ [REGISTER]: errorReply(429, 'rate_limited', { 'Retry-After': '60' }) });
    renderApp('/register');
    const user = userEvent.setup({ advanceTimers: vi.advanceTimersByTime });
    await fill(user);
    await user.click(submitButton());

    expect(await screen.findByRole('alert')).toHaveTextContent('Too many attempts. Try again later.');
    expect(submitButton()).toBeDisabled();
    expect(field('Surname')).toBeDisabled();

    await act(() => vi.advanceTimersByTimeAsync(61_000));
    expect(submitButton()).toBeEnabled();
    expect(field('Surname')).toHaveValue('Kovacs');
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('on a server error shows the generic error, and Try again sends the same details', async () => {
    const { api, user } = setup(serverError, userReply(USER, 201));
    await fill(user);
    await user.click(submitButton());
    expect(await screen.findByRole('alert')).toHaveTextContent(GENERIC);

    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await welcome()).toBeInTheDocument();
    expect(api.bodies(REGISTER)).toEqual([BODY, BODY]);
  });

  it('on a 400 the browser did not predict, Try again returns to the filled form without resending', async () => {
    const { api, user } = setup(errorReply(400, 'validation_failed'));
    await fill(user);
    await user.click(submitButton());
    expect(await screen.findByRole('alert')).toHaveTextContent(GENERIC);

    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('button', { name: 'Create account' })).toBeEnabled();
    expect(field('Login')).toHaveValue('anna.k');
    expect(field('Password')).toHaveValue('secret123');
    expect(field('Name')).toHaveValue('Anna');
    expect(field('Surname')).toHaveValue('Kovacs');
    expect(api.count(REGISTER)).toBe(1);
  });
});
