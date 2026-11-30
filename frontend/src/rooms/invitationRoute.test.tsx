import { render, screen, waitFor } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { afterEach, describe, expect, it } from 'vitest';
import { App } from '../App';
import { signInTarget } from '../app/signInTarget';
import { LOGIN, ME, REGISTER, USER, noSession, stubApi, userReply } from '../test/api';
import { returnToWindow } from '../test/browser';

/**
 * The join page is the root path "/". The invitation token is in the URL fragment (REQ-R050), and
 * the fragment is kept through login and registration (REQ-R008, ANSWER-R78). A normal login goes to
 * the welcome page as before.
 */

const TOKEN = 'Q4mZ8vL2kR9sT1wA';
const ENDED = 'Your session has ended. Log in again.';

const heading = (name: string) => screen.findByRole('heading', { level: 1, name });
const button = (name: string) => screen.getByRole('button', { name });

function openAddress(address: string): void {
  window.history.replaceState({}, '', address);
}

/** The session check is over: no busy skeleton is left on screen. */
const checkSettled = () => waitFor(() => expect(document.querySelector('[aria-busy="true"]')).toBeNull());

async function logIn(user: UserEvent): Promise<void> {
  await user.type(screen.getByLabelText('Login'), 'anna.k');
  await user.type(screen.getByLabelText('Password'), 'secret123');
  await user.click(button('Log in'));
}

afterEach(() => {
  window.history.replaceState({}, '', '/');
});

describe('the join page at the root path', () => {
  it('shows the login screen first to a visitor, and keeps the fragment in the address', async () => {
    stubApi({ [ME]: noSession });
    openAddress(`/#${TOKEN}`);
    render(<App />);

    expect(await heading('Log in')).toBeInTheDocument();
    expect(window.location.pathname).toBe('/login');
    expect(window.location.hash).toBe(`#${TOKEN}`);
    expect(screen.queryByText(ENDED)).not.toBeInTheDocument();
  });

  it('returns a visitor to the root path with the fragment after login', async () => {
    const api = stubApi({ [ME]: [noSession, userReply(USER)], [LOGIN]: userReply(USER) });
    openAddress(`/#${TOKEN}`);
    render(<App />);
    const user = userEvent.setup();
    await heading('Log in');

    await logIn(user);

    await waitFor(() => expect(window.location.pathname).toBe('/'));
    expect(window.location.hash).toBe(`#${TOKEN}`);
    await checkSettled();
    expect(screen.queryByRole('heading', { name: /^Welcome/ })).not.toBeInTheDocument();
    expect(api.count(LOGIN)).toBe(1);
  });

  it('keeps the fragment through registration, then returns the visitor to the root path', async () => {
    stubApi({ [ME]: [noSession, userReply(USER)], [REGISTER]: userReply(USER, 201) });
    openAddress(`/#${TOKEN}`);
    render(<App />);
    const user = userEvent.setup();
    await heading('Log in');

    await user.click(screen.getByRole('link', { name: 'Create an account' }));
    expect(await heading('Create an account')).toBeInTheDocument();
    expect(window.location.pathname).toBe('/register');
    expect(window.location.hash).toBe(`#${TOKEN}`);

    await user.type(screen.getByLabelText('Login'), 'anna.k');
    await user.type(screen.getByLabelText('Password'), 'secret123');
    await user.type(screen.getByLabelText('Name'), 'Anna');
    await user.type(screen.getByLabelText('Surname'), 'Kovacs');
    await user.click(button('Create account'));

    await waitFor(() => expect(window.location.pathname).toBe('/'));
    expect(window.location.hash).toBe(`#${TOKEN}`);
  });

  it('keeps the fragment when the visitor moves from the registration page back to login', async () => {
    stubApi({ [ME]: noSession });
    openAddress(`/register#${TOKEN}`);
    render(<App />);
    const user = userEvent.setup();
    await heading('Create an account');

    await user.click(screen.getByRole('link', { name: 'Log in' }));

    expect(await heading('Log in')).toBeInTheDocument();
    expect(window.location.pathname).toBe('/login');
    expect(window.location.hash).toBe(`#${TOKEN}`);
  });

  it('shows the join page to a signed-in user, with the fragment still in the address', async () => {
    stubApi({ [ME]: userReply(USER) });
    openAddress(`/#${TOKEN}`);
    render(<App />);

    await checkSettled();
    expect(screen.queryByRole('heading', { name: 'Log in' })).not.toBeInTheDocument();
    expect(screen.getByRole('main')).toBeInTheDocument();
    expect(window.location.pathname).toBe('/');
    expect(window.location.hash).toBe(`#${TOKEN}`);
  });

  it('leads a session that ends on the join page to the login page, with the notice and the fragment', async () => {
    stubApi({ [ME]: [userReply(USER), noSession] });
    openAddress(`/#${TOKEN}`);
    render(<App />);
    await checkSettled();

    await returnToWindow();

    expect(await heading('Log in')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(ENDED);
    expect(window.location.pathname).toBe('/login');
    expect(window.location.hash).toBe(`#${TOKEN}`);
  });

  it('a normal login without a fragment still goes to the welcome page', async () => {
    stubApi({ [ME]: userReply(USER), [LOGIN]: userReply(USER) });
    openAddress('/login');
    render(<App />);
    const user = userEvent.setup();
    await heading('Log in');

    await logIn(user);

    expect(await heading('Welcome, Anna Kovacs')).toBeInTheDocument();
    expect(window.location.pathname).toBe('/welcome');
    expect(window.location.hash).toBe('');
  });
});

describe('signInTarget', () => {
  it('goes to the welcome page without a fragment', () => {
    expect(signInTarget('')).toBe('/welcome');
  });

  it('goes back to the join page with the same fragment', () => {
    expect(signInTarget(`#${TOKEN}`)).toEqual({ pathname: '/', hash: `#${TOKEN}` });
  });
});
